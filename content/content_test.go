package content

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	fixtureStarter  = "package x\n\nfunc F() int { return 0 }\n"
	fixtureSolution = "package x\n\nfunc F() int { return 1 }\n"
	fixtureTest     = "package x\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {}\n"
)

func validChapter() Chapter {
	return Chapter{
		Title:     "Hello",
		Land:      "Hello Meadow",
		Intro:     "A meadow.",
		LearnMore: []Link{{Title: "LGWT", URL: "https://quii.gitbook.io/learn-go-with-tests"}},
		Levels: []Level{
			{
				Type:        "predict",
				Prompt:      "What does it print?",
				Explanation: "Concatenation.",
				Code:        "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"a\" + \"b\") }\n",
				Choices:     []string{"ab", "a b"},
				Answer:      "ab",
			},
			{
				Type:        "order",
				Prompt:      "Put the lines in order.",
				Explanation: "Declare before use.",
				Before:      "package main\n\nimport \"fmt\"\n\nfunc main() {",
				Lines:       []string{"\ta := 1", "\tb := a + 1", "\tfmt.Println(b)"},
				After:       "}",
				Output:      "2",
			},
			{
				Type:        "fill-blank",
				Prompt:      "Fill the gap.",
				Explanation: "The plus operator.",
				Code:        "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(1 ___ 1) }\n",
				Answers:     [][]string{{"+"}},
				Output:      "2",
			},
		},
		Boss: Boss{
			Name:            "The Test Troll",
			Emoji:           "🧌",
			Intro:           "Make TestF go green.",
			File:            "x.go",
			TestFile:        "x_test.go",
			StarterCompiles: true,
			Hints:           []string{"Return 1."},
		},
	}
}

// chapterFS builds a filesystem holding one chapter directory per entry.
func chapterFS(t *testing.T, chapters map[string]Chapter) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	for id, ch := range chapters {
		data, err := json.Marshal(ch)
		if err != nil {
			t.Fatal(err)
		}
		fsys[id+"/chapter.json"] = &fstest.MapFile{Data: data}
		fsys[id+"/testdata/starter/"+ch.Boss.File] = &fstest.MapFile{Data: []byte(fixtureStarter)}
		fsys[id+"/testdata/solution/"+ch.Boss.File] = &fstest.MapFile{Data: []byte(fixtureSolution)}
		fsys[id+"/testdata/"+ch.Boss.TestFile] = &fstest.MapFile{Data: []byte(fixtureTest)}
	}
	return fsys
}

func validFS(t *testing.T) fstest.MapFS {
	return chapterFS(t, map[string]Chapter{"01-x": validChapter()})
}

func TestLoadValidChapter(t *testing.T) {
	b, err := LoadFS(validFS(t))
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	if len(b.Chapters) != 1 {
		t.Fatalf("got %d chapters, want 1", len(b.Chapters))
	}
	ch := b.Chapters[0]
	if ch.ID != "01-x" {
		t.Errorf("ID = %q, want %q", ch.ID, "01-x")
	}
	if ch.Boss.Starter != fixtureStarter {
		t.Errorf("Starter = %q", ch.Boss.Starter)
	}
	if ch.Boss.Solution != fixtureSolution {
		t.Errorf("Solution = %q", ch.Boss.Solution)
	}
	if ch.Boss.Test != fixtureTest {
		t.Errorf("Test = %q", ch.Boss.Test)
	}
	if got, ok := b.Chapter("01-x"); !ok || got.ID != "01-x" {
		t.Errorf("Chapter(01-x) = %v, %v", got.ID, ok)
	}
	if _, ok := b.Chapter("nope"); ok {
		t.Error("Chapter(nope) found, want not found")
	}
}

func TestLoadSortsChaptersByID(t *testing.T) {
	b, err := LoadFS(chapterFS(t, map[string]Chapter{"02-b": validChapter(), "01-a": validChapter()}))
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	if len(b.Chapters) != 2 || b.Chapters[0].ID != "01-a" || b.Chapters[1].ID != "02-b" {
		t.Fatalf("chapters not sorted: %+v", ids(b))
	}
}

func ids(b Book) []string {
	var out []string
	for _, ch := range b.Chapters {
		out = append(out, ch.ID)
	}
	return out
}

func TestLoadRejects(t *testing.T) {
	cases := []struct {
		name   string
		want   string // part of the error naming the reason
		mutate func(ch *Chapter)
		fsMod  func(fsys fstest.MapFS)
	}{
		{name: "two levels", want: "want 3", mutate: func(ch *Chapter) { ch.Levels = ch.Levels[:2] }},
		{name: "unknown type", want: "unknown type", mutate: func(ch *Chapter) { ch.Levels[0].Type = "riddle" }},
		{name: "predict answer not a choice", want: "not one of the choices", mutate: func(ch *Chapter) { ch.Levels[0].Answer = "abc" }},
		{name: "fill-blank gap count mismatch", want: "answer lists", mutate: func(ch *Chapter) {
			ch.Levels[2].Answers = [][]string{{"+"}, {"-"}}
		}},
		{name: "spot-bug line out of range", want: "outside the code", mutate: func(ch *Chapter) {
			ch.Levels[2] = Level{
				Type:   "spot-bug",
				Prompt: "Find the bug.",
				Code:   "package main\n\nfunc main() {}\n",
				// Code has 3 lines.
				BugLine: 4,
				Fix:     "func main() { println() }",
				Output:  "x",
			}
		}},
		{name: "order without output", want: "needs output", mutate: func(ch *Chapter) { ch.Levels[1].Output = "" }},
		{name: "missing solution file", want: "solution", fsMod: func(fsys fstest.MapFS) {
			delete(fsys, "01-x/testdata/solution/x.go")
		}},
		{name: "three hints", want: "hints", mutate: func(ch *Chapter) { ch.Boss.Hints = []string{"a", "b", "c"} }},
		{name: "no learnMore", want: "learnMore", mutate: func(ch *Chapter) { ch.LearnMore = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ch := validChapter()
			if tc.mutate != nil {
				tc.mutate(&ch)
			}
			fsys := chapterFS(t, map[string]Chapter{"01-x": ch})
			if tc.fsMod != nil {
				tc.fsMod(fsys)
			}
			_, err := LoadFS(fsys)
			if err == nil {
				t.Fatal("LoadFS succeeded, want error")
			}
			if !strings.Contains(err.Error(), "01-x") {
				t.Errorf("error %q does not name the chapter", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not mention %q", err, tc.want)
			}
		})
	}
}
