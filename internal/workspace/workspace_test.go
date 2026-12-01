package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ncongduy/learn-golang/content"
)

const (
	starter = "package hello\n\nfunc Hello() string { return \"\" }\n"
	test    = "package hello\n\nimport \"testing\"\n\nfunc TestHello(t *testing.T) {}\n"
)

func chapter() content.Chapter {
	return content.Chapter{ID: "01-hello", Boss: content.Boss{
		File: "hello.go", TestFile: "hello_test.go", Starter: starter, Test: test,
	}}
}

func newWorkspace(t *testing.T) Workspace {
	return Workspace{Dir: filepath.Join(t.TempDir(), "bosses")}
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestReadCreatesModuleAndStarter(t *testing.T) {
	w := newWorkspace(t)
	got, err := w.ReadFile(chapter())
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if got != starter {
		t.Errorf("ReadFile = %q, want the starter", got)
	}
	if want := filepath.Join(w.Dir, "01-hello", "hello.go"); w.Path(chapter()) != want {
		t.Errorf("Path = %q, want %q", w.Path(chapter()), want)
	}
	if mod := readFile(t, filepath.Join(w.Dir, "go.mod")); mod != "module bosses\n\ngo 1.24\n" {
		t.Errorf("go.mod = %q", mod)
	}
	// The locked test sits next to the player's file, so their own editor
	// sees it too.
	if got := readFile(t, filepath.Join(w.Dir, "01-hello", "hello_test.go")); got != test {
		t.Errorf("test file = %q", got)
	}
}

func TestReadKeepsPlayerEdits(t *testing.T) {
	w := newWorkspace(t)
	if err := w.WriteFile(chapter(), "package hello // edited\n"); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	got, err := w.ReadFile(chapter())
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if got != "package hello // edited\n" {
		t.Errorf("ReadFile = %q, want the edited file", got)
	}
}

func TestResetRestoresStarter(t *testing.T) {
	w := newWorkspace(t)
	if err := w.WriteFile(chapter(), "package hello // edited\n"); err != nil {
		t.Fatal(err)
	}
	got, err := w.Reset(chapter())
	if err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if got != starter || readFile(t, w.Path(chapter())) != starter {
		t.Errorf("after Reset: returned %q, on disk %q", got, readFile(t, w.Path(chapter())))
	}
}

func TestPrepareRunRestoresLockedTest(t *testing.T) {
	w := newWorkspace(t)
	if _, err := w.ReadFile(chapter()); err != nil {
		t.Fatal(err)
	}
	testPath := filepath.Join(w.Dir, "01-hello", "hello_test.go")
	if err := os.WriteFile(testPath, []byte("package hello // tampered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir, err := w.PrepareRun(chapter())
	if err != nil {
		t.Fatalf("PrepareRun: %v", err)
	}
	if dir != filepath.Join(w.Dir, "01-hello") {
		t.Errorf("dir = %q", dir)
	}
	if got := readFile(t, testPath); got != test {
		t.Errorf("test file = %q, want the canonical test", got)
	}
}

func TestEnsureRecreatesDeletedGoMod(t *testing.T) {
	w := newWorkspace(t)
	if err := w.Ensure(chapter()); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(w.Dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if err := w.Ensure(chapter()); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if mod := readFile(t, filepath.Join(w.Dir, "go.mod")); mod != "module bosses\n\ngo 1.24\n" {
		t.Errorf("go.mod = %q", mod)
	}
}
