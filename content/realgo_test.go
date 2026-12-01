package content

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ncongduy/learn-golang/internal/runner"
)

// These tests check every piece of teaching content against the real Go
// toolchain, so a wrong answer key can never ship.

func mustLoad(t *testing.T) Book {
	t.Helper()
	b, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return b
}

func TestEmbeddedBookLoads(t *testing.T) {
	b := mustLoad(t)
	if _, ok := b.Chapter("01-hello"); !ok {
		t.Fatalf("chapter 01-hello missing; have %v", ids(b))
	}
}

func TestPuzzlesAgainstRealGo(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	for _, ch := range mustLoad(t).Chapters {
		for i, l := range ch.Levels {
			t.Run(fmt.Sprintf("%s/%d", ch.ID, i+1), func(t *testing.T) {
				t.Parallel()
				checkLevel(t, l)
			})
		}
	}
}

func checkLevel(t *testing.T, l Level) {
	switch l.Type {
	case "predict":
		bin, log := build(t, l.Code)
		if bin == "" {
			t.Fatalf("code does not compile:\n%s", log)
		}
		for range 3 { // catch output that changes between runs
			if got := runBin(t, bin); got != l.Answer {
				t.Fatalf("program prints %q, answer is %q", got, l.Answer)
			}
		}
	case "order":
		expectOutput(t, orderProgram(l, l.Lines), l.Output)
		for i := 0; i+1 < len(l.Lines); i++ {
			if l.Lines[i] == l.Lines[i+1] {
				continue
			}
			swapped := append([]string(nil), l.Lines...)
			swapped[i], swapped[i+1] = swapped[i+1], swapped[i]
			if got, ok := buildAndRun(t, orderProgram(l, swapped)); ok && got == l.Output {
				t.Errorf("swapping lines %d and %d also prints %q: the order is ambiguous", i+1, i+2, got)
			}
		}
	case "spot-bug":
		if got, ok := buildAndRun(t, l.Code); ok && got == l.Output {
			t.Errorf("the buggy code already prints the expected %q", got)
		}
		lines := strings.Split(l.Code, "\n")
		lines[l.BugLine-1] = l.Fix
		expectOutput(t, strings.Join(lines, "\n"), l.Output)
	case "fill-blank":
		for i, variants := range l.Answers {
			for _, v := range variants {
				gaps := make([]string, len(l.Answers))
				for j := range gaps {
					gaps[j] = l.Answers[j][0]
				}
				gaps[i] = v
				expectOutput(t, fillGaps(l.Code, gaps), l.Output)
			}
		}
	default:
		t.Fatalf("no real-Go check for type %q", l.Type)
	}
}

func orderProgram(l Level, lines []string) string {
	return l.Before + "\n" + strings.Join(lines, "\n") + "\n" + l.After
}

func fillGaps(code string, gaps []string) string {
	for _, g := range gaps {
		code = strings.Replace(code, Gap, g, 1)
	}
	return code
}

func expectOutput(t *testing.T, src, want string) {
	t.Helper()
	bin, log := build(t, src)
	if bin == "" {
		t.Fatalf("program does not compile:\n%s\n--- source ---\n%s", log, src)
	}
	if got := runBin(t, bin); got != want {
		t.Fatalf("program prints %q, want %q\n--- source ---\n%s", got, want, src)
	}
}

// buildAndRun reports the program's stdout, or compiled == false.
func buildAndRun(t *testing.T, src string) (stdout string, compiled bool) {
	t.Helper()
	bin, _ := build(t, src)
	if bin == "" {
		return "", false
	}
	return runBin(t, bin), true
}

// build compiles src as a main package and returns the binary's path, or ""
// and the compiler output.
func build(t *testing.T, src string) (bin, log string) {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module snippet\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "main.go"), src)
	bin = filepath.Join(dir, "prog")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", string(out)
	}
	return bin, ""
}

// runBin returns the binary's stdout with trailing newlines trimmed.
// A non-zero exit (a panic, say) still returns whatever was printed.
func runBin(t *testing.T, bin string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, bin).Output()
	if ctx.Err() != nil {
		t.Fatalf("program ran longer than 10s")
	}
	return strings.TrimRight(string(out), "\n")
}

func writeFile(t *testing.T, name, data string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBossesAgainstRealGo(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	for _, ch := range mustLoad(t).Chapters {
		t.Run(ch.ID, func(t *testing.T) {
			t.Parallel()
			b := ch.Boss
			start := runBoss(t, b, b.Starter)
			if b.StarterCompiles {
				if start.State != runner.Fighting {
					t.Errorf("starter: state %q, want %q\n%s", start.State, runner.Fighting, start.Output)
				}
			} else if start.State != runner.Shielded {
				t.Errorf("starter: state %q, want %q\n%s", start.State, runner.Shielded, start.Output)
			}
			if sol := runBoss(t, b, b.Solution); sol.State != runner.Defeated {
				t.Errorf("solution: state %q, want %q\n%s", sol.State, runner.Defeated, sol.Output)
			}
		})
	}
}

func runBoss(t *testing.T, b Boss, src string) runner.Result {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module boss\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, b.File), src)
	writeFile(t, filepath.Join(dir, b.TestFile), b.Test)
	r, err := runner.Run(context.Background(), dir, 20*time.Second)
	if err != nil {
		t.Fatalf("runner.Run: %v", err)
	}
	return r
}
