// Package workspace manages bosses/, the nested Go module where the player
// writes boss code. It lives outside the game's own module so a starter
// that doesn't compile never breaks the game's build.
package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ncongduy/learn-golang/content"
)

const goMod = "module bosses\n\ngo 1.24\n"

// Workspace is the player's bosses/ directory.
type Workspace struct {
	Dir string // absolute path to bosses/
}

// Path is the file the player edits for a chapter's boss.
func (w Workspace) Path(ch content.Chapter) string {
	return filepath.Join(w.dir(ch), ch.Boss.File)
}

func (w Workspace) dir(ch content.Chapter) string {
	return filepath.Join(w.Dir, ch.ID)
}

func (w Workspace) testPath(ch content.Chapter) string {
	return filepath.Join(w.dir(ch), ch.Boss.TestFile)
}

// Ensure creates whatever is missing: go.mod, the boss directory, the
// starter file and the locked test file. Existing files are left alone.
func (w Workspace) Ensure(ch content.Chapter) error {
	if err := os.MkdirAll(w.dir(ch), 0o755); err != nil {
		return err
	}
	for _, f := range []struct{ name, data string }{
		{filepath.Join(w.Dir, "go.mod"), goMod},
		{w.Path(ch), ch.Boss.Starter},
		{w.testPath(ch), ch.Boss.Test},
	} {
		if err := writeIfMissing(f.name, f.data); err != nil {
			return err
		}
	}
	return nil
}

func writeIfMissing(name, data string) error {
	_, err := os.Stat(name)
	if err == nil {
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.WriteFile(name, []byte(data), 0o644)
}

// ReadFile returns the player's boss code, creating it from the starter on
// first use.
func (w Workspace) ReadFile(ch content.Chapter) (string, error) {
	if err := w.Ensure(ch); err != nil {
		return "", err
	}
	data, err := os.ReadFile(w.Path(ch))
	return string(data), err
}

// WriteFile saves the player's boss code.
func (w Workspace) WriteFile(ch content.Chapter, src string) error {
	if err := w.Ensure(ch); err != nil {
		return err
	}
	return os.WriteFile(w.Path(ch), []byte(src), 0o644)
}

// Reset replaces the player's boss code with the starter.
func (w Workspace) Reset(ch content.Chapter) (string, error) {
	if err := w.WriteFile(ch, ch.Boss.Starter); err != nil {
		return "", err
	}
	return ch.Boss.Starter, nil
}

// PrepareRun makes the boss directory ready for `go test`: everything is
// in place and the locked test file is restored, whatever the player did
// to it. It returns the directory to run in.
func (w Workspace) PrepareRun(ch content.Chapter) (string, error) {
	if err := w.Ensure(ch); err != nil {
		return "", err
	}
	if err := os.WriteFile(w.testPath(ch), []byte(ch.Boss.Test), 0o644); err != nil {
		return "", err
	}
	return w.dir(ch), nil
}
