package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ncongduy/learn-golang/content"
	"github.com/ncongduy/learn-golang/internal/game"
	"github.com/ncongduy/learn-golang/internal/progress"
	"github.com/ncongduy/learn-golang/internal/runner"
	"github.com/ncongduy/learn-golang/internal/workspace"
)

const starterSrc = "package a\n\nfunc A() int { return 0 }\n"

func fixtureBook() content.Book {
	ch := func(id string) content.Chapter {
		lvl := content.Level{Type: "predict", Choices: []string{"1", "2"}, Answer: "2"}
		return content.Chapter{
			ID:     id,
			Title:  "Chapter " + id,
			Levels: []content.Level{lvl, lvl, lvl},
			Boss: content.Boss{
				Name: "Boss " + id, File: "a.go", TestFile: "a_test.go",
				Starter: starterSrc, Test: "package a\n",
			},
		}
	}
	return content.Book{Chapters: []content.Chapter{ch("01-a"), ch("02-b")}}
}

type fixture struct {
	h    http.Handler
	ws   workspace.Workspace
	runs chan string // directories the stub Run was called with
}

func newFixture(t *testing.T, run func(ctx context.Context, dir string) (runner.Result, error)) fixture {
	t.Helper()
	tmp := t.TempDir()
	f := fixture{
		ws:   workspace.Workspace{Dir: filepath.Join(tmp, "bosses")},
		runs: make(chan string, 10),
	}
	if run == nil {
		run = func(ctx context.Context, dir string) (runner.Result, error) {
			return runner.Result{State: runner.Fighting}, nil
		}
	}
	f.h = New(Config{
		Book:      fixtureBook(),
		Store:     progress.NewStore(filepath.Join(tmp, ".progress.json")),
		Workspace: f.ws,
		Static:    fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<h1>shell</h1>")}},
		Token:     testToken,
		Port:      testPort,
		Run: func(ctx context.Context, dir string) (runner.Result, error) {
			f.runs <- dir
			return run(ctx, dir)
		},
	})
	return f
}

func (f fixture) call(t *testing.T, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	return do(f.h, method, target, withCookie(testToken), func(r *http.Request) {
		r.Body = httpBody(buf.Bytes())
		r.ContentLength = int64(buf.Len())
	})
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("decoding %q: %v", w.Body.String(), err)
	}
	return v
}

type stateResp struct {
	Progress progress.Progress `json:"progress"`
	Unlocks  game.Unlocks      `json:"unlocks"`
	Stars    int               `json:"stars"`
	MaxStars int               `json:"maxStars"`
}

func (f fixture) state(t *testing.T) stateResp {
	t.Helper()
	w := f.call(t, "GET", "/api/state", nil)
	expectStatus(t, w, http.StatusOK)
	return decode[stateResp](t, w)
}

type fileResp struct {
	Name, Path, Content string
}

func TestStaticServed(t *testing.T) {
	w := do(newFixture(t, nil).h, "GET", "/")
	expectStatus(t, w, http.StatusOK)
	if !strings.Contains(w.Body.String(), "shell") {
		t.Errorf("body = %q", w.Body.String())
	}
}

func TestContent(t *testing.T) {
	f := newFixture(t, nil)
	w := f.call(t, "GET", "/api/content", nil)
	expectStatus(t, w, http.StatusOK)
	b := decode[content.Book](t, w)
	if len(b.Chapters) != 2 || b.Chapters[0].Boss.Starter != starterSrc {
		t.Errorf("content = %+v", b)
	}
}

func TestStateFresh(t *testing.T) {
	s := newFixture(t, nil).state(t)
	if s.Stars != 0 || s.MaxStars != 18 {
		t.Errorf("stars %d / %d, want 0 / 18", s.Stars, s.MaxStars)
	}
	if !s.Unlocks.Lands["01-a"] || s.Unlocks.Lands["02-b"] {
		t.Errorf("lands = %v", s.Unlocks.Lands)
	}
}

type checkResp struct {
	Correct bool `json:"correct"`
	Stars   int  `json:"stars"`
}

func TestCheckCorrectRecordsStars(t *testing.T) {
	f := newFixture(t, nil)
	w := f.call(t, "POST", "/api/level/01-a/1/check", map[string]any{
		"attempt": game.Attempt{Choice: "2"}, "wrongSoFar": 1,
	})
	expectStatus(t, w, http.StatusOK)
	if r := decode[checkResp](t, w); !r.Correct || r.Stars != 2 {
		t.Errorf("check = %+v, want correct with 2 stars", r)
	}
	if s := f.state(t); s.Progress.Levels["01-a/1"] != 2 || s.Stars != 2 {
		t.Errorf("state after check: levels %v, stars %d", s.Progress.Levels, s.Stars)
	}
}

func TestCheckWrongRecordsNothing(t *testing.T) {
	f := newFixture(t, nil)
	w := f.call(t, "POST", "/api/level/01-a/1/check", map[string]any{
		"attempt": game.Attempt{Choice: "1"}, "wrongSoFar": 0,
	})
	expectStatus(t, w, http.StatusOK)
	if r := decode[checkResp](t, w); r.Correct {
		t.Errorf("check = %+v, want incorrect", r)
	}
	if s := f.state(t); len(s.Progress.Levels) != 0 {
		t.Errorf("levels = %v, want none", s.Progress.Levels)
	}
}

func TestRevealNeverLowers(t *testing.T) {
	f := newFixture(t, nil)
	f.call(t, "POST", "/api/level/01-a/2/check", map[string]any{"attempt": game.Attempt{Choice: "2"}})
	w := f.call(t, "POST", "/api/level/01-a/2/reveal", nil)
	expectStatus(t, w, http.StatusOK)
	if r := decode[checkResp](t, w); r.Stars != 3 {
		t.Errorf("reveal returned %d stars, want the stored best 3", r.Stars)
	}
	w = f.call(t, "POST", "/api/level/01-a/3/reveal", nil)
	if r := decode[checkResp](t, w); r.Stars != 1 {
		t.Errorf("reveal of unsolved level returned %d stars, want 1", r.Stars)
	}
	if s := f.state(t); s.Progress.Levels["01-a/2"] != 3 || s.Progress.Levels["01-a/3"] != 1 {
		t.Errorf("levels = %v", s.Progress.Levels)
	}
}

func TestBossFileRoundTrip(t *testing.T) {
	f := newFixture(t, nil)
	w := f.call(t, "GET", "/api/boss/01-a/file", nil)
	expectStatus(t, w, http.StatusOK)
	got := decode[fileResp](t, w)
	if got.Name != "a.go" || got.Content != starterSrc || got.Path != filepath.Join(f.ws.Dir, "01-a", "a.go") {
		t.Errorf("file = %+v", got)
	}
	w = f.call(t, "PUT", "/api/boss/01-a/file", map[string]string{"content": "package a // mine\n"})
	expectStatus(t, w, http.StatusNoContent)
	w = f.call(t, "GET", "/api/boss/01-a/file", nil)
	if got := decode[fileResp](t, w); got.Content != "package a // mine\n" {
		t.Errorf("after PUT content = %q", got.Content)
	}
}

func TestBossRunDefeatRecords(t *testing.T) {
	f := newFixture(t, func(ctx context.Context, dir string) (runner.Result, error) {
		return runner.Result{State: runner.Defeated, Tests: []runner.Test{{Name: "TestA", Passed: true}}}, nil
	})
	w := f.call(t, "POST", "/api/boss/01-a/run", nil)
	expectStatus(t, w, http.StatusOK)
	if r := decode[runner.Result](t, w); r.State != runner.Defeated {
		t.Errorf("result = %+v", r)
	}
	dir := <-f.runs
	if dir != filepath.Join(f.ws.Dir, "01-a") {
		t.Errorf("ran in %q", dir)
	}
	if _, err := os.Stat(filepath.Join(dir, "a_test.go")); err != nil {
		t.Errorf("locked test not prepared: %v", err)
	}
	if s := f.state(t); !s.Progress.Bosses["01-a"] || !s.Unlocks.Lands["02-b"] {
		t.Errorf("after defeat: bosses %v, lands %v", s.Progress.Bosses, s.Unlocks.Lands)
	}
}

func TestBossRunFightingRecordsNothing(t *testing.T) {
	f := newFixture(t, nil)
	expectStatus(t, f.call(t, "POST", "/api/boss/01-a/run", nil), http.StatusOK)
	if s := f.state(t); s.Progress.Bosses["01-a"] {
		t.Error("boss recorded as defeated after a fighting result")
	}
}

func TestBossRunConcurrentIs409(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	f := newFixture(t, func(ctx context.Context, dir string) (runner.Result, error) {
		close(entered)
		<-release
		return runner.Result{State: runner.Fighting}, nil
	})
	first := make(chan *httptest.ResponseRecorder)
	go func() { first <- f.call(t, "POST", "/api/boss/01-a/run", nil) }()
	<-entered
	expectStatus(t, f.call(t, "POST", "/api/boss/01-a/run", nil), http.StatusConflict)
	close(release)
	expectStatus(t, <-first, http.StatusOK)
}

func TestBossReset(t *testing.T) {
	f := newFixture(t, nil)
	f.call(t, "PUT", "/api/boss/01-a/file", map[string]string{"content": "package a // mine\n"})
	w := f.call(t, "POST", "/api/boss/01-a/reset", nil)
	expectStatus(t, w, http.StatusOK)
	if got := decode[fileResp](t, w); got.Content != starterSrc {
		t.Errorf("reset content = %q", got.Content)
	}
}

func TestUnknownChapter404(t *testing.T) {
	f := newFixture(t, nil)
	expectStatus(t, f.call(t, "GET", "/api/boss/99-x/file", nil), http.StatusNotFound)
	expectStatus(t, f.call(t, "POST", "/api/level/99-x/1/check", map[string]any{}), http.StatusNotFound)
}

func TestLevelOutOfRange404(t *testing.T) {
	f := newFixture(t, nil)
	for _, n := range []string{"0", "4", "x"} {
		expectStatus(t, f.call(t, "POST", "/api/level/01-a/"+n+"/reveal", nil), http.StatusNotFound)
	}
}

func TestBadJSONIs400(t *testing.T) {
	f := newFixture(t, nil)
	w := do(f.h, "POST", "/api/level/01-a/1/check", withCookie(testToken), func(r *http.Request) {
		r.Body = httpBody([]byte("{nope"))
	})
	expectStatus(t, w, http.StatusBadRequest)
}

func TestBodyTooLarge(t *testing.T) {
	f := newFixture(t, nil)
	big := strings.Repeat("x", 2<<20)
	w := f.call(t, "PUT", "/api/boss/01-a/file", map[string]string{"content": big})
	if w.Code < 400 || w.Code >= 500 {
		t.Errorf("status = %d, want 4xx", w.Code)
	}
}

func httpBody(b []byte) io.ReadCloser { return io.NopCloser(bytes.NewReader(b)) }
