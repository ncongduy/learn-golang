package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"
	"sync"

	"github.com/ncongduy/learn-golang/content"
	"github.com/ncongduy/learn-golang/internal/game"
	"github.com/ncongduy/learn-golang/internal/progress"
	"github.com/ncongduy/learn-golang/internal/runner"
	"github.com/ncongduy/learn-golang/internal/workspace"
)

// maxBody caps every request body.
const maxBody = 1 << 20

// Config is everything the server needs.
type Config struct {
	Book      content.Book
	Store     *progress.Store
	Workspace workspace.Workspace
	Static    fs.FS
	Token     string
	Port      int
	Run       func(ctx context.Context, dir string) (runner.Result, error)
}

type api struct {
	Config
	running sync.Mutex // one boss run at a time
}

// New returns the game's HTTP handler: the static UI and the JSON API,
// behind the security checks.
func New(cfg Config) http.Handler {
	a := &api{Config: cfg}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(cfg.Static))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "no such API route")
	})
	mux.HandleFunc("GET /api/content", a.content)
	mux.HandleFunc("GET /api/state", a.state)
	mux.HandleFunc("POST /api/level/{chapter}/{n}/check", a.check)
	mux.HandleFunc("POST /api/level/{chapter}/{n}/reveal", a.reveal)
	mux.HandleFunc("GET /api/boss/{chapter}/file", a.getFile)
	mux.HandleFunc("PUT /api/boss/{chapter}/file", a.putFile)
	mux.HandleFunc("POST /api/boss/{chapter}/run", a.run)
	mux.HandleFunc("POST /api/boss/{chapter}/reset", a.reset)
	return secure(cfg.Port, cfg.Token, mux)
}

func (a *api) content(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.Book)
}

func (a *api) state(w http.ResponseWriter, r *http.Request) {
	p, err := a.Store.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	maxStars := 0
	for _, ch := range a.Book.Chapters {
		maxStars += 3 * len(ch.Levels)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"progress": p,
		"unlocks":  game.Unlock(a.Book, p),
		"stars":    game.TotalStars(p),
		"maxStars": maxStars,
	})
}

// level finds the chapter and level named in the URL, writing a 404 if
// there is none.
func (a *api) level(w http.ResponseWriter, r *http.Request) (key string, l content.Level, ok bool) {
	ch, ok := a.chapter(w, r)
	if !ok {
		return "", content.Level{}, false
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 || n > len(ch.Levels) {
		writeError(w, http.StatusNotFound, "no such level")
		return "", content.Level{}, false
	}
	return game.LevelKey(ch.ID, n), ch.Levels[n-1], true
}

func (a *api) chapter(w http.ResponseWriter, r *http.Request) (content.Chapter, bool) {
	ch, ok := a.Book.Chapter(r.PathValue("chapter"))
	if !ok {
		writeError(w, http.StatusNotFound, "no such chapter")
	}
	return ch, ok
}

// readJSON decodes the request body into v, writing a 4xx on failure.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v)
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		writeError(w, http.StatusRequestEntityTooLarge, "request too large")
		return false
	case err != nil:
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func (a *api) check(w http.ResponseWriter, r *http.Request) {
	key, l, ok := a.level(w, r)
	if !ok {
		return
	}
	var req struct {
		Attempt    game.Attempt `json:"attempt"`
		WrongSoFar int          `json:"wrongSoFar"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if !game.Check(l, req.Attempt) {
		writeJSON(w, http.StatusOK, map[string]any{"correct": false, "stars": 0})
		return
	}
	stars := game.Stars(req.WrongSoFar)
	if _, err := a.Store.Update(func(p *progress.Progress) { p.SetStars(key, stars) }); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"correct": true, "stars": stars})
}

func (a *api) reveal(w http.ResponseWriter, r *http.Request) {
	key, _, ok := a.level(w, r)
	if !ok {
		return
	}
	p, err := a.Store.Update(func(p *progress.Progress) { p.SetStars(key, 1) })
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stars": p.Levels[key]})
}

func (a *api) writeFile(w http.ResponseWriter, ch content.Chapter, src string) {
	writeJSON(w, http.StatusOK, map[string]string{
		"name":    ch.Boss.File,
		"path":    a.Workspace.Path(ch),
		"content": src,
	})
}

func (a *api) getFile(w http.ResponseWriter, r *http.Request) {
	ch, ok := a.chapter(w, r)
	if !ok {
		return
	}
	src, err := a.Workspace.ReadFile(ch)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.writeFile(w, ch, src)
}

func (a *api) putFile(w http.ResponseWriter, r *http.Request) {
	ch, ok := a.chapter(w, r)
	if !ok {
		return
	}
	var req struct {
		Content string `json:"content"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if err := a.Workspace.WriteFile(ch, req.Content); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) run(w http.ResponseWriter, r *http.Request) {
	ch, ok := a.chapter(w, r)
	if !ok {
		return
	}
	if !a.running.TryLock() {
		writeError(w, http.StatusConflict, "a test run is already in progress")
		return
	}
	defer a.running.Unlock()
	dir, err := a.Workspace.PrepareRun(ch)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	res, err := a.Run(r.Context(), dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not run go test: "+err.Error())
		return
	}
	if res.State == runner.Defeated {
		if _, err := a.Store.Update(func(p *progress.Progress) { p.Defeat(ch.ID) }); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *api) reset(w http.ResponseWriter, r *http.Request) {
	ch, ok := a.chapter(w, r)
	if !ok {
		return
	}
	src, err := a.Workspace.Reset(ch)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.writeFile(w, ch, src)
}
