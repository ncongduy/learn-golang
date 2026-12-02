// Package content loads and validates the game's chapters.
package content

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"
)

// Book is every chapter of the game, sorted by ID.
type Book struct {
	Chapters []Chapter `json:"chapters"`
}

// Chapter returns the chapter with the given ID.
func (b Book) Chapter(id string) (Chapter, bool) {
	for _, ch := range b.Chapters {
		if ch.ID == id {
			return ch, true
		}
	}
	return Chapter{}, false
}

// Chapter is one land: three puzzle levels and a boss.
type Chapter struct {
	ID        string  `json:"id"` // directory name, not read from JSON
	Title     string  `json:"title"`
	Land      string  `json:"land"`
	Intro     string  `json:"intro"`
	LearnMore []Link  `json:"learnMore"`
	Levels    []Level `json:"levels"`
	Boss      Boss    `json:"boss"`
}

// Link is a "Learn more" reference.
type Link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Level is one puzzle. Which fields are used depends on Type.
type Level struct {
	Type        string     `json:"type"` // "predict" | "order" | "spot-bug" | "fill-blank"
	Prompt      string     `json:"prompt"`
	Explanation string     `json:"explanation"`
	Code        string     `json:"code,omitempty"`    // predict, spot-bug, fill-blank (fill-blank gaps are "___")
	Choices     []string   `json:"choices,omitempty"` // predict
	Answer      string     `json:"answer,omitempty"`  // predict: exact choice; also the program's stdout
	Before      string     `json:"before,omitempty"`  // order: code above the lines
	Lines       []string   `json:"lines,omitempty"`   // order: correct order
	After       string     `json:"after,omitempty"`   // order: code below the lines
	BugLine     int        `json:"bugLine,omitempty"` // spot-bug, 1-based line of Code
	Fix         string     `json:"fix,omitempty"`     // spot-bug: replacement for that line
	Answers     [][]string `json:"answers,omitempty"` // fill-blank: accepted variants per gap
	Output      string     `json:"output,omitempty"`  // order, spot-bug, fill-blank: stdout of the correct program
}

// Boss is the chapter's final fight: real Go tests the player must pass.
type Boss struct {
	Name            string   `json:"name"`
	Emoji           string   `json:"emoji"`
	Intro           string   `json:"intro"`
	File            string   `json:"file"`     // e.g. "sum.go"
	TestFile        string   `json:"testFile"` // e.g. "sum_test.go"
	StarterCompiles bool     `json:"starterCompiles"`
	Hints           []string `json:"hints"`
	Starter         string   `json:"starter"`  // filled from testdata/starter/<File>
	Solution        string   `json:"solution"` // filled from testdata/solution/<File>
	Test            string   `json:"test"`     // filled from testdata/<TestFile>
}

// Gap is the placeholder a fill-blank puzzle uses for each gap.
const Gap = "___"

// LoadFS reads every */chapter.json in fsys together with its boss files,
// and validates them.
func LoadFS(fsys fs.FS) (Book, error) {
	paths, err := fs.Glob(fsys, "*/chapter.json")
	if err != nil {
		return Book{}, err
	}
	sort.Strings(paths)
	var b Book
	for _, p := range paths {
		id := path.Dir(p)
		ch, err := loadChapter(fsys, id, p)
		if err != nil {
			return Book{}, fmt.Errorf("chapter %s: %w", id, err)
		}
		b.Chapters = append(b.Chapters, ch)
	}
	return b, nil
}

func loadChapter(fsys fs.FS, id, p string) (Chapter, error) {
	data, err := fs.ReadFile(fsys, p)
	if err != nil {
		return Chapter{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var ch Chapter
	if err := dec.Decode(&ch); err != nil {
		return Chapter{}, err
	}
	ch.ID = id
	if err := validate(ch); err != nil {
		return Chapter{}, err
	}
	files := []struct {
		dst  *string
		name string
	}{
		{&ch.Boss.Starter, path.Join(id, "testdata", "starter", ch.Boss.File)},
		{&ch.Boss.Solution, path.Join(id, "testdata", "solution", ch.Boss.File)},
		{&ch.Boss.Test, path.Join(id, "testdata", ch.Boss.TestFile)},
	}
	for _, f := range files {
		src, err := fs.ReadFile(fsys, f.name)
		if err != nil {
			return Chapter{}, fmt.Errorf("boss file: %w", err)
		}
		*f.dst = string(src)
	}
	return ch, nil
}

func validate(ch Chapter) error {
	if len(ch.LearnMore) == 0 {
		return errors.New("learnMore needs at least one link")
	}
	if len(ch.Levels) != 3 {
		return fmt.Errorf("has %d levels, want 3", len(ch.Levels))
	}
	for i, l := range ch.Levels {
		if err := validateLevel(l); err != nil {
			return fmt.Errorf("level %d (%s): %w", i+1, l.Type, err)
		}
	}
	b := ch.Boss
	switch {
	case b.Name == "":
		return errors.New("boss needs a name")
	case b.File == "":
		return errors.New("boss needs a file")
	case b.TestFile == "":
		return errors.New("boss needs a testFile")
	case len(b.Hints) > 2:
		return fmt.Errorf("boss has %d hints, want at most 2 (the solution is the last hint)", len(b.Hints))
	}
	return nil
}

func validateLevel(l Level) error {
	switch l.Type {
	case "predict":
		switch {
		case l.Code == "":
			return errors.New("needs code")
		case len(l.Choices) < 2:
			return errors.New("needs at least 2 choices")
		case !slices.Contains(l.Choices, l.Answer):
			return fmt.Errorf("answer %q is not one of the choices", l.Answer)
		}
	case "order":
		switch {
		case len(l.Lines) < 3:
			return errors.New("needs at least 3 lines")
		case l.Output == "":
			return errors.New("needs output")
		}
	case "spot-bug":
		lines := strings.Split(strings.TrimRight(l.Code, "\n"), "\n")
		switch {
		case l.Code == "":
			return errors.New("needs code")
		case l.BugLine < 1 || l.BugLine > len(lines):
			return fmt.Errorf("bugLine %d is outside the code's %d lines", l.BugLine, len(lines))
		case l.Fix == "":
			return errors.New("needs fix")
		case l.Output == "":
			return errors.New("needs output")
		}
	case "fill-blank":
		gaps := strings.Count(l.Code, Gap)
		switch {
		case gaps == 0:
			return fmt.Errorf("code has no %s gaps", Gap)
		case gaps != len(l.Answers):
			return fmt.Errorf("code has %d gaps but %d answer lists", gaps, len(l.Answers))
		case l.Output == "":
			return errors.New("needs output")
		}
		for i, variants := range l.Answers {
			if len(variants) == 0 {
				return fmt.Errorf("gap %d has no accepted answers", i+1)
			}
			for _, v := range variants {
				if strings.TrimSpace(v) == "" {
					return fmt.Errorf("gap %d has a blank answer", i+1)
				}
			}
		}
	default:
		return fmt.Errorf("unknown type %q", l.Type)
	}
	return nil
}
