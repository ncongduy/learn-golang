// Gopher Adventure: learn Go by playing. Run it with `go run .` and open
// the link it prints.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/ncongduy/learn-golang/content"
	"github.com/ncongduy/learn-golang/internal/progress"
	"github.com/ncongduy/learn-golang/internal/runner"
	"github.com/ncongduy/learn-golang/internal/server"
	"github.com/ncongduy/learn-golang/internal/workspace"
	"github.com/ncongduy/learn-golang/web"
)

const (
	preferredAddr = "127.0.0.1:8042"
	testTimeout   = 20 * time.Second
)

func main() {
	noOpen := flag.Bool("no-open", false, "don't open a browser, just print the link")
	flag.Parse()
	if err := run(*noOpen); err != nil {
		fmt.Fprintln(os.Stderr, "gopher adventure:", err)
		os.Exit(1)
	}
}

func run(noOpen bool) error {
	book, err := content.Load()
	if err != nil {
		return err
	}
	bossDir, err := filepath.Abs("bosses")
	if err != nil {
		return err
	}
	l, err := listen(preferredAddr)
	if err != nil {
		return err
	}
	port := l.Addr().(*net.TCPAddr).Port
	token := rand.Text()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{
		Handler: server.New(server.Config{
			Book:      book,
			Store:     progress.NewStore(".progress.json"),
			Workspace: workspace.Workspace{Dir: bossDir},
			Static:    web.FS(),
			Token:     token,
			Port:      port,
			Run: func(ctx context.Context, dir string) (runner.Result, error) {
				return runner.Run(ctx, dir, testTimeout)
			},
		}),
		ReadHeaderTimeout: 10 * time.Second,
		// Requests (and the test runs they start) end when the game stops.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	url := fmt.Sprintf("http://127.0.0.1:%d/auth?token=%s", port, token)
	fmt.Printf("🐹 Gopher Adventure is running.\n")
	fmt.Printf("   Open: %s\n", url)
	fmt.Printf("   Your boss code lives in: %s\n", bossDir)
	fmt.Printf("   Press Ctrl+C to stop.\n")
	if !noOpen {
		if err := openBrowser(url); err != nil {
			fmt.Printf("   (Couldn't open a browser by itself, so open the link above.)\n")
		}
	}

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(l) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	fmt.Println("\nBye! Your progress is saved.")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}

// listen listens on the preferred loopback address, or on any free
// loopback port if that one is taken.
func listen(preferred string) (net.Listener, error) {
	l, err := net.Listen("tcp", preferred)
	if err == nil {
		return l, nil
	}
	return net.Listen("tcp", "127.0.0.1:0")
}

// openBrowser asks the operating system to open url.
func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // reap the process
	return nil
}
