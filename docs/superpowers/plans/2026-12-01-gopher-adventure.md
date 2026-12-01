# Gopher Adventure Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.
> **This repo's owner:** execute inline with superpowers:executing-plans, one task at a time.

**Goal:** A locally-run Go program that serves a browser game where players learn Go through puzzle levels and "boss" fights that run real `go test` on their own code.

**Architecture:** One stdlib-only Go binary (`go run .`) embeds the web UI and chapter content, listens on 127.0.0.1, and exposes a small token-protected JSON API. All game rules (answer checking, stars, unlocks, progress) live in tested Go packages; the browser UI (vanilla JS, no build step) only renders and calls the API. Boss code lives in a git-ignored nested Go module `bosses/` that the player edits in the game or in their own editor.

**Tech Stack:** Go ≥1.24 stdlib (`net/http`, `embed`, `os/exec`, `encoding/json`), HTML/CSS/ES-module JS, vendored CodeMirror 5.65.x (MIT). Dev-only verification: Playwright MCP browser tools.

**Spec:** `docs/superpowers/specs/2026-12-01-gopher-adventure-design.md`

**Deviations from the spec (builder calls — tell the user at handoff):**
1. Answer checking moved from the browser to the Go server, so every game rule is covered by `go test` and players/devs need no JS test tooling. API therefore is `GET /api/state` + level `check`/`reveal` endpoints instead of `GET|PUT /api/progress`.
2. Content package lives at `content/` (not `internal/content/`) because `//go:embed` cannot reach parent directories.
3. Art is emoji + CSS (no gopher image files), so no image licensing is needed in v1.

## Global Constraints

- Module path `github.com/ncongduy/learn-golang`; `go 1.24` in `go.mod`; **no `require` lines** (stdlib only). Local toolchain is go1.26.3.
- Frontend: plain HTML/CSS/ES-module JS, no build step, no Node for players. Only third-party code: CodeMirror 5.65.x under `web/static/vendor/codemirror/` with its `LICENSE`.
- Server listens on `127.0.0.1` only; preferred port `8042`, fallback to a random free port.
- Security (all required, all tested): `Host` must be `127.0.0.1:<port>` or `localhost:<port>`; `Origin`, if present, must be `http://127.0.0.1:<port>` or `http://localhost:<port>`; every `/api/*` request needs cookie `gopher_token` equal to the per-start token (`crypto/rand.Text()`), set by `GET /auth?token=…` as `HttpOnly; SameSite=Strict; Path=/`.
- Player workspace `bosses/` (nested module, `module bosses`, `go 1.24`) and `.progress.json` live in the directory the game starts in; both git-ignored.
- Chapter IDs: `01-hello`, `02-integers`, `03-iteration`, `04-arrays`, `05-structs`, `06-pointers`, `07-maps`. Exactly 3 levels each. Level key = `"<chapterID>/<n>"`, n = 1..3.
- Stars: 0 wrong tries before success → 3★, 1 → 2★, ≥2 → 1★. "Reveal answer" appears after 3 wrong checks and records 1★. Best stars kept, never lowered. Max total 63★.
- Boss: ≤2 authored hints, then the final hint shows the full reference solution. Result states: `shielded`, `fighting`, `defeated`, `timeout`. `go test -timeout=20s`; hard kill of the whole process tree at timeout + 10s.
- UI copy in English; desktop-first; puzzle screens usable at 375px wide.
- Linux, macOS, Windows: use `path/filepath`, `.exe` suffix where building binaries, per-OS process-tree kill; `.gitattributes` forces LF.
- Credits: Learn Go with Tests (MIT) in README, `THIRD_PARTY_NOTICES.md`, and every chapter's `learnMore`.
- Every task: TDD (check first, watch it fail, make it pass), then superpowers:verification-before-completion, then commit on `ai/gopher-adventure`. Commit messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.

## Review Focus

1. **Player code that never ends** (infinite loop, long sleep) → the run ends as `timeout` within ~30s, no stray CPU-burning process, and the game keeps answering. Test: Task 2 `TestRunLoopTimesOut`.
2. **Browser tab left open across a game restart** (old token) → the page says "open the link printed in your terminal", not a blank or broken screen. Tests: Task 7 `TestAPIRequiresToken`; Task 9 browser check of the auth screen.
3. **Port 8042 already taken** (second copy running, other app) → game starts on another free port and prints the right URL. Test: Task 9 `TestListenFallsBackWhenPortBusy`.
4. **`.progress.json` hand-edited into invalid JSON** → game starts fresh, keeps a `.progress.json.bak`, doesn't crash. Test: Task 4 `TestLoadCorruptFileBacksUpAndStartsFresh`.
5. **Player edits the locked test file or deletes `bosses/go.mod` in their own editor** → next run restores both from the embedded copies. Tests: Task 6 `TestPrepareRunRestoresLockedTest`, `TestEnsureRecreatesDeletedGoMod`.

---

## File Structure

```
go.mod  .gitignore  .gitattributes  main.go  main_test.go
content/
  content.go          types, LoadFS, validation, Book.Chapter
  embed.go            //go:embed, Load()
  content_test.go     validation tests (fstest.MapFS fixtures)
  realgo_test.go      every puzzle + boss checked with the real Go toolchain (skipped with -short)
  NN-slug/chapter.json
  NN-slug/testdata/<testFile>             locked boss test
  NN-slug/testdata/starter/<file>         boss starter
  NN-slug/testdata/solution/<file>        reference solution
internal/runner/      runner.go, kill_unix.go, kill_windows.go, runner_test.go, testdata/{pass,fail,nocompile,loop}/
internal/progress/    progress.go, progress_test.go
internal/game/        game.go, game_test.go          answer checks, stars, unlocks
internal/workspace/   workspace.go, workspace_test.go  player's bosses/ module
internal/server/      security.go, security_test.go, api.go, api_test.go
web/embed.go  web/embed_test.go
web/static/index.html  style.css  js/{api.js,app.js,map.js,level.js,boss.js,code.js}  vendor/codemirror/…
README.md  LICENSE  THIRD_PARTY_NOTICES.md  .github/workflows/ci.yml
```

---

### Task 1: Content model and validation

**Files:**
- Create: `go.mod`, `.gitignore` (`/bosses/`, `/.progress.json`, `/.progress.json.bak`), `.gitattributes` (`* text=auto eol=lf`)
- Create: `content/content.go`
- Test: `content/content_test.go`

**Interfaces:**
- Produces (package `content`):

```go
type Book struct{ Chapters []Chapter `json:"chapters"` }       // sorted by ID
func (b Book) Chapter(id string) (Chapter, bool)
type Chapter struct {
	ID        string  `json:"id"`        // directory name, not read from JSON
	Title     string  `json:"title"`
	Land      string  `json:"land"`
	Intro     string  `json:"intro"`
	LearnMore []Link  `json:"learnMore"`
	Levels    []Level `json:"levels"`
	Boss      Boss    `json:"boss"`
}
type Link struct{ Title, URL string }  // json:"title", json:"url"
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
func LoadFS(fsys fs.FS) (Book, error) // reads */chapter.json + boss files, validates
```

Validation rules (each error message names the chapter ID): exactly 3 levels; known type; `predict`: code, ≥2 choices, answer ∈ choices; `order`: ≥3 lines, output non-empty; `spot-bug`: code, 1 ≤ bugLine ≤ line count, fix and output non-empty; `fill-blank`: count of `___` in code == len(answers) ≥ 1, every gap has ≥1 non-empty variant, output non-empty; boss: name, file, testFile, and the three boss files present; len(hints) ≤ 2; learnMore has ≥1 link.

- [ ] **Step 1: `go mod init github.com/ncongduy/learn-golang`, set `go 1.24`, add `.gitignore`, `.gitattributes`.**
- [ ] **Step 2: Write the failing tests** with an in-test `fstest.MapFS` fixture builder `validChapter()` (one chapter `01-x` with a predict, order, fill-blank level and boss files):

```go
func TestLoadValidChapter(t *testing.T) {
	b, err := LoadFS(validFS())
	// err == nil; len(b.Chapters) == 1; b.Chapters[0].ID == "01-x"
	// Boss.Starter/Solution/Test equal the fixture file contents
	// b.Chapter("01-x") found; b.Chapter("nope") not found
}
func TestLoadSortsChaptersByID(t *testing.T) // fixture dirs "02-b", "01-a" → order 01-a, 02-b
func TestLoadRejects(t *testing.T) // table; each case mutates validFS and expects error containing "01-x":
	// "two levels", "unknown type", "predict answer not a choice", "fill-blank gap count mismatch",
	// "spot-bug line out of range", "order without output", "missing solution file", "three hints", "no learnMore"
```

- [ ] **Step 3: Run** `go test ./content/` → FAIL (`LoadFS` undefined).
- [ ] **Step 4: Implement** `content.go` (`fs.Glob(fsys, "*/chapter.json")`, `json.Unmarshal` with `DisallowUnknownFields`, ID = `path.Dir`, boss files via `fs.ReadFile` at `<id>/testdata/…`).
- [ ] **Step 5: Run** `go test ./content/ && go vet ./...` → PASS.
- [ ] **Step 6: Commit** `feat(content): chapter model and validation`.

---

### Task 2: Test runner

**Files:**
- Create: `internal/runner/runner.go`, `internal/runner/kill_unix.go` (`//go:build !windows`), `internal/runner/kill_windows.go`
- Create fixtures: `internal/runner/testdata/{pass,fail,nocompile,loop}/` each with `go.mod` (`module fixture`, `go 1.24`), `add.go`, `add_test.go`
- Test: `internal/runner/runner_test.go`

**Interfaces:**
- Produces (package `runner`):

```go
type State string
const (
	Shielded State = "shielded"
	Fighting State = "fighting"
	Defeated State = "defeated"
	TimedOut State = "timeout"
)
type Test struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
}
type Result struct {
	State  State  `json:"state"`
	Tests  []Test `json:"tests"` // leaf tests only, sorted by name
	Output string `json:"output"`
}
// Run runs `go test -json -count=1 -timeout=<timeout> .` in dir.
// The error is only for failing to start `go`; test failures are in Result.
func Run(ctx context.Context, dir string, timeout time.Duration) (Result, error)
```

Fixtures: `pass` — `TestAdd` with subtests `one` and `two`, both pass. `fail` — `Add` returns `a - b`; subtests `positive` (Add(2,3)==5, fails) and `zero` (Add(0,0)==0, passes). `nocompile` — `add.go` is just `package fixture`. `loop` — `Add` is `for {}`.

- [ ] **Step 1: Write the failing tests**

```go
func TestRunPassIsDefeated(t *testing.T) // State Defeated; Tests == [{TestAdd/one true} {TestAdd/two true}]
func TestRunFailIsFighting(t *testing.T) // State Fighting; Tests == [{TestAdd/positive false} {TestAdd/zero true}]; parent TestAdd absent
func TestRunNoCompileIsShielded(t *testing.T) // State Shielded; Output contains "undefined: Add"; len(Tests) == 0
func TestRunLoopTimesOut(t *testing.T) // Run(ctx, "testdata/loop", 2*time.Second): State TimedOut; returns in < 30s
```

- [ ] **Step 2: Run** `go test ./internal/runner/` → FAIL (`Run` undefined).
- [ ] **Step 3: Implement.** Approach:
  - `exec.CommandContext` with a context deadline of `timeout + 10s`, `Dir = dir`, env = `os.Environ()` + `GOWORK=off`. Capture stdout (JSON) and stderr.
  - `prepare(cmd)` per OS sets `cmd.Cancel` to kill the whole tree and sets `cmd.WaitDelay = 2s`. Unix: `SysProcAttr{Setpgid: true}` and `syscall.Kill(-pid, SIGKILL)`. Windows: `taskkill /T /F /PID <pid>`.
  - Decode stdout events `{Action, Test, Output, FailedBuild}`:
    - Collect `build-output` text into `buildOut` and all `Output` into `allOut`.
    - Shielded if any `build-fail`, or a package `fail` with `FailedBuild != ""`, or there were no JSON events at all (then Output = stderr).
    - TimedOut if the context deadline was hit or `allOut` contains `"panic: test timed out after"`.
    - Final pass/fail per test name. Leaf tests = no other name has the prefix `name + "/"`.
    - Defeated if the exit code is 0 and ≥1 leaf test ran and all passed. Otherwise Fighting.
- [ ] **Step 4: Run** `go test ./internal/runner/ && GOOS=windows go vet ./internal/runner/` → PASS. After the loop test, `pgrep -f fixture.test` returns nothing.
- [ ] **Step 5: Commit** `feat(runner): run go test and classify boss state`.

---

### Task 3: Chapter 1 content, embedding, and real-Go content checks

**Files:**
- Create: `content/embed.go`, `content/realgo_test.go`
- Create: `content/01-hello/chapter.json`, `content/01-hello/testdata/hello_test.go`, `…/testdata/starter/hello.go`, `…/testdata/solution/hello.go`

**Interfaces:**
- Consumes: `LoadFS` (Task 1), `runner.Run` (Task 2).
- Produces: `func Load() (Book, error)` (embedded via `//go:embed */chapter.json */testdata`).

Real-Go checks (each `t.Run("<chapterID>/<n>")`, `t.Parallel()`, `t.Skip` when `testing.Short()`). Helper: `buildAndRun(t, src) (stdout string, compiled bool)` writes `go.mod` (`module snippet`, `go 1.24`) and `main.go` to a temp dir, runs `go build -o prog[.exe]`, then runs the binary with a 10s timeout. Outputs are compared after trimming trailing `\n`.
- `predict`: compiles. Running it 3 times gives stdout == `Answer` every time.
- `order`: `Before + "\n" + join(Lines, "\n") + "\n" + After` compiles and prints `Output`. For each adjacent pair with different text, the swapped program fails to compile or prints something else (catches puzzles with two valid orders).
- `spot-bug`: `Code` as-is fails to compile or prints ≠ `Output`. `Code` with line `BugLine` replaced by `Fix` prints `Output`.
- `fill-blank`: for each gap i and each variant v (other gaps filled with their first variant), the program prints `Output`.
- Bosses: copy starter + test into a temp module (`module boss`, `go 1.24`) and call `runner.Run`. If `StarterCompiles`, expect State `fighting` with ≥1 failing test. Otherwise expect `shielded`. Solution + test → `defeated`.

**Chapter 1 spec** (land "Hello Meadow", boss "The Silent Sentry" 🗿, `package hello`, file `hello.go`, test `hello_test.go`, `starterCompiles: true`):
- Boss test (adapted from LGWT Hello, World): `TestHello` subtests, using an `assertCorrectMessage(t testing.TB, got, want string)` helper:
  - "saying hello to people": `Hello("Chris", "")` → `"Hello, Chris"`
  - "empty string defaults to 'World'": `Hello("", "")` → `"Hello, World"`
  - "in Spanish": `Hello("Elodie", "Spanish")` → `"Hola, Elodie"`
  - "in French": `Hello("Lauren", "French")` → `"Bonjour, Lauren"`
- Starter: `func Hello(name, language string) string { return "" }`. Solution: the LGWT final version (switch on language, prefix constants).
- Levels: L1 `predict` (string concatenation in `fmt.Println`). L2 `order` (3+ body lines of `main` building and printing a greeting). L3 `spot-bug` (the empty-name default uses `!=` instead of `==`).
- learnMore: LGWT `https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/hello-world` + one `https://go.dev/` page. Intro is 2–3 lines; boss intro is one line in the "make TestHello go green" style. Hints: 1–2.

- [ ] **Step 1: Write `realgo_test.go`** (checks above) and `TestEmbeddedBookLoads` (`Load()` returns no error and chapter `01-hello`).
- [ ] **Step 2: Run** `go test ./content/` → FAIL (`Load` undefined / no content).
- [ ] **Step 3: Write the boss test file and starter first**, then `embed.go` and `chapter.json`. Run `go test ./content/ -run 'TestBosses'` → FAIL ("missing solution file").
- [ ] **Step 4: Write the solution and the 3 puzzles.** Run `go test ./content/` → PASS. Then run `go test -short ./content/` → PASS quickly.
- [ ] **Step 5: Sanity-check the checks.** Temporarily change one predict `answer` and run → FAIL naming `01-hello/1`. Revert.
- [ ] **Step 6: Commit** `feat(content): chapter 1 and real-Go content checks`.

---

### Task 4: Progress store

**Files:** Create `internal/progress/progress.go`; Test `internal/progress/progress_test.go`

**Interfaces:**
- Produces (package `progress`):

```go
type Progress struct {
	Version int             `json:"version"` // 1
	Levels  map[string]int  `json:"levels"`  // level key → best stars 1..3
	Bosses  map[string]bool `json:"bosses"`  // chapter ID → defeated
}
func New() Progress                               // Version 1, non-nil empty maps
func (p *Progress) SetStars(levelKey string, stars int) // clamps to 1..3, keeps max
func (p *Progress) Defeat(chapterID string)
type Store struct{ /* path, mutex */ }
func NewStore(path string) *Store
func (s *Store) Load() (Progress, error)
func (s *Store) Update(fn func(*Progress)) (Progress, error) // load → fn → atomic save (temp file + rename), under the mutex
```

- [ ] **Step 1: Write failing tests:** `TestLoadMissingFileIsFresh` (== `New()`); `TestUpdatePersists` (SetStars("01-hello/1",2) → new Store on same path → Load gives 2); `TestSetStarsKeepsBestAndClamps` (3 then 1 → 3; 0 → 1; 9 → 3); `TestLoadCorruptFileBacksUpAndStartsFresh` (write `{not json` → Load returns `New()`, nil error, `<path>.bak` holds the old bytes); `TestLoadNilMapsAreInitialised` (file `{"version":1}` → maps non-nil).
- [ ] **Step 2: Run** `go test ./internal/progress/` → FAIL.
- [ ] **Step 3: Implement.** Corrupt file → `os.Rename(path, path+".bak")` + `log.Printf`.
- [ ] **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `feat(progress): local progress store`.

---

### Task 5: Game rules

**Files:** Create `internal/game/game.go`; Test `internal/game/game_test.go`

**Interfaces:**
- Consumes: `content.Level`, `content.Book` (Task 1), `progress.Progress` (Task 4).
- Produces (package `game`):

```go
type Attempt struct {
	Choice string   `json:"choice,omitempty"` // predict
	Lines  []string `json:"lines,omitempty"`  // order
	Line   int      `json:"line,omitempty"`   // spot-bug, 1-based
	Gaps   []string `json:"gaps,omitempty"`   // fill-blank
}
func Check(l content.Level, a Attempt) bool
func Stars(wrongBefore int) int
func LevelKey(chapterID string, n int) string // "01-hello/1"
type Unlocks struct {
	Lands  map[string]bool `json:"lands"`
	Levels map[string]bool `json:"levels"`
	Bosses map[string]bool `json:"bosses"`
}
func Unlock(b content.Book, p progress.Progress) Unlocks
func TotalStars(p progress.Progress) int
```

Rules: chapter i is open if i == 0 or chapter i-1's boss is defeated. Level n is open if its land is open and (n == 1 or level n-1 has ≥1★). A boss is open if its land is open and all 3 levels have ≥1★. Order puzzles compare line text, so identical lines can swap. Fill-blank trims spaces and must match one of the variants exactly (case-sensitive).

- [ ] **Step 1: Write failing tests:** `TestCheckPredict`, `TestCheckOrder` (right order true; swapped false; two identical `}` lines swapped still true; wrong length false), `TestCheckSpotBug`, `TestCheckFillBlank` (`"  int "` accepted for variant `"int"`; second variant accepted; wrong gap count false), `TestStars` (0→3, 1→2, 2→1, 7→1), `TestUnlockFresh` (only land 1 and `01/1` open; boss closed), `TestUnlockBossAfterAllLevels`, `TestUnlockNextLandAfterBoss` (land 2 and its level 1 open; its level 2 closed), `TestTotalStars`.
- [ ] **Step 2: Run** `go test ./internal/game/` → FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `feat(game): answer checks, stars and unlock rules`.

---

### Task 6: Player workspace

**Files:** Create `internal/workspace/workspace.go`; Test `internal/workspace/workspace_test.go`

**Interfaces:**
- Consumes: `content.Chapter` (Task 1).
- Produces (package `workspace`):

```go
type Workspace struct{ Dir string } // absolute path to bosses/
func (w Workspace) Path(ch content.Chapter) string            // <Dir>/<ch.ID>/<ch.Boss.File>
func (w Workspace) Ensure(ch content.Chapter) error           // go.mod ("module bosses\n\ngo 1.24\n") and starter if missing
func (w Workspace) ReadFile(ch content.Chapter) (string, error) // Ensure, then read
func (w Workspace) WriteFile(ch content.Chapter, src string) error
func (w Workspace) Reset(ch content.Chapter) (string, error)  // overwrite with starter
func (w Workspace) PrepareRun(ch content.Chapter) (string, error) // Ensure, rewrite <TestFile> from ch.Boss.Test, return boss dir
```

- [ ] **Step 1: Write failing tests** (temp dir, chapter built in the test): `TestReadCreatesModuleAndStarter`, `TestReadKeepsPlayerEdits`, `TestResetRestoresStarter`, `TestPrepareRunRestoresLockedTest` (tampered test file → canonical after PrepareRun), `TestEnsureRecreatesDeletedGoMod`.
- [ ] **Step 2: Run** `go test ./internal/workspace/` → FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `feat(workspace): player boss module`.

---

### Task 7: Server security layer

**Files:** Create `internal/server/security.go`; Test `internal/server/security_test.go`

**Interfaces:**
- Produces: `func secure(port int, token string, next http.Handler) http.Handler`, which also serves `GET /auth?token=…`. A good token → set cookie `gopher_token` (`HttpOnly`, `SameSite=Strict`, `Path=/`) and `303` to `/`. A bad token → `401`. All errors are JSON `{"error": "<message>"}`.

- [ ] **Step 1: Write failing tests** (port 8042, token `"T"`, `next` returns 200):

```go
func TestRejectsForeignHost(t *testing.T)    // Host "evil.example:8042" → 403; also "127.0.0.1:9999" → 403
func TestAcceptsLoopbackHosts(t *testing.T)  // "127.0.0.1:8042", "localhost:8042" on "/" → 200
func TestRejectsCrossOrigin(t *testing.T)    // Origin "https://evil.example" → 403; Origin "http://localhost:8042" → 200
func TestAPIRequiresToken(t *testing.T)      // /api/state: no cookie → 401; cookie "wrong" → 401; cookie "T" → 200
func TestAuthExchange(t *testing.T)          // /auth?token=T → 303, Location "/", Set-Cookie gopher_token=T with HttpOnly + SameSite=Strict; ?token=x → 401
func TestStaticNeedsNoToken(t *testing.T)    // "/" with no cookie → 200
```

- [ ] **Step 2: Run** `go test ./internal/server/` → FAIL.
- [ ] **Step 3: Implement.** Use `subtle.ConstantTimeCompare` for the token. Check the Host before anything else, then the Origin, then the token (`/api/` prefix only).
- [ ] **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `feat(server): loopback, origin and token protection`.

---

### Task 8: Server API

**Files:** Create `internal/server/api.go`; Test `internal/server/api_test.go`

**Interfaces:**
- Consumes: Tasks 1, 2, 4, 5, 6, 7.
- Produces:

```go
type Config struct {
	Book      content.Book
	Store     *progress.Store
	Workspace workspace.Workspace
	Static    fs.FS
	Token     string
	Port      int
	Run       func(ctx context.Context, dir string) (runner.Result, error)
}
func New(cfg Config) http.Handler // secure(...) around a ServeMux
```

Routes (bodies capped at 1 MB with `http.MaxBytesReader`, errors `{"error": …}`):

| Route | Request | Response |
|---|---|---|
| `GET /` (static) | — | `http.FileServerFS(cfg.Static)` |
| `GET /api/content` | — | `content.Book` |
| `GET /api/state` | — | `{"progress": Progress, "unlocks": Unlocks, "stars": int, "maxStars": int}` |
| `POST /api/level/{chapter}/{n}/check` | `{"attempt": Attempt, "wrongSoFar": int}` | `{"correct": bool, "stars": int}`; if correct, records `Stars(wrongSoFar)` |
| `POST /api/level/{chapter}/{n}/reveal` | — | records 1★ (never lowers); returns `{"stars": <stored best>}` |
| `GET /api/boss/{chapter}/file` | — | `{"name", "path", "content"}` (`path` = `Workspace.Path`) |
| `PUT /api/boss/{chapter}/file` | `{"content": string}` | `204` |
| `POST /api/boss/{chapter}/run` | — | `runner.Result`; on `defeated`, records `Defeat`. `409` if a run is already in progress |
| `POST /api/boss/{chapter}/reset` | — | `{"name", "path", "content"}` |

Unknown chapter, or n outside 1..3 → `404`.

- [ ] **Step 1: Write failing tests** (fixture Book with two chapters, temp Store + Workspace, a stub `Run`, requests carrying Host `127.0.0.1:8042` and cookie `gopher_token=T`): `TestContent`, `TestStateFresh` (stars 0, maxStars 6 for 2 chapters, land 1 open), `TestCheckCorrectRecordsStars` (wrongSoFar 1 → stars 2 in state), `TestCheckWrongRecordsNothing`, `TestRevealNeverLowers` (3★ then reveal → still 3), `TestBossFileRoundTrip` (GET gives starter; PUT; GET gives new content), `TestBossRunDefeatRecords`, `TestBossRunConcurrentIs409` (the stub blocks on a channel), `TestBossReset`, `TestUnknownChapter404`, `TestLevelOutOfRange404`, `TestBodyTooLarge` (2 MB PUT → 4xx).
- [ ] **Step 2: Run** `go test ./internal/server/` → FAIL.
- [ ] **Step 3: Implement** (Go 1.22 `ServeMux` patterns, `sync.Mutex.TryLock` for runs).
- [ ] **Step 4: Run** `go test ./internal/...` → PASS.
- [ ] **Step 5: Commit** `feat(server): game API`.

---

### Task 9: Startup and app shell

**Files:**
- Create: `main.go`, `main_test.go`, `web/embed.go`, `web/embed_test.go`
- Create: `web/static/index.html`, `web/static/style.css`, `web/static/js/api.js`, `web/static/js/app.js`

**Interfaces:**
- Consumes: `server.New`, `content.Load`, `runner.Run`, `progress.NewStore`, `workspace.Workspace`.
- Produces:
  - `func listen(preferred string) (net.Listener, error)` (main). Tries `127.0.0.1:8042`, falls back to `127.0.0.1:0`.
  - `func openBrowser(url string) error` (`xdg-open` / `open` / `rundll32 url.dll,FileProtocolHandler`).
  - Flag `-no-open`.
  - `web.FS() fs.FS` (sub-FS rooted at `static`).
  - JS: `api.js` exports `class AuthError extends Error`, and `async function api(method, path, body)`, which throws `AuthError` on 401 and `Error(json.error)` on other non-2xx.
  - JS: `app.js` hash router. Routes: `#/` map, `#/land/{id}`, `#/level/{id}/{n}`, `#/boss/{id}`. `refresh()` re-fetches `/api/state`. Renderers come from Tasks 10–12; until then each route shows its name.

Startup prints exactly this shape:

```
🐹 Gopher Adventure is running.
   Open: http://127.0.0.1:<port>/auth?token=<token>
   Your boss code lives in: <absolute bosses dir>
   Press Ctrl+C to stop.
```

- [ ] **Step 1: Write failing tests:** `TestListenFallsBackWhenPortBusy` (occupy a port, call `listen` with that address → a different port on 127.0.0.1); `TestListenUsesPreferredWhenFree`; `TestWebFSHasShell` (`index.html`, `js/app.js`, `js/api.js` exist).
- [ ] **Step 2: Run** `go test . ./web/` → FAIL.
- [ ] **Step 3: Implement** `main.go` wiring: `Run = func(ctx, dir) { return runner.Run(ctx, dir, 20*time.Second) }`, `Workspace.Dir = filepath.Abs("bosses")`, `Store = progress.NewStore(".progress.json")`, graceful shutdown on Ctrl+C. Then the shell: on `AuthError`, app.js shows the auth screen ("This tab isn't connected to the game. Open the link printed in your terminal — it starts with http://127.0.0.1"). Otherwise it shows the header "Gopher Adventure ★ <stars> / <maxStars>".
- [ ] **Step 4: Run** `go test ./... -short` → PASS.
- [ ] **Step 5: Browser check.** Run `go run . -no-open` in the background and use the printed URL with the Playwright tools:
  - the auth URL shows the header `★ 0 / 21` (only chapter 1 exists for now)
  - restart the game, then reload the old tab → the auth screen appears
  - `curl -s -o /dev/null -w '%{http_code}' -H 'Host: evil.example' http://127.0.0.1:<port>/` → `403`
- [ ] **Step 6: Commit** `feat: startup, browser open and app shell`.

---

### Task 10: World map and land screens

**Files:** Create `web/static/js/map.js`; Modify `web/static/js/app.js`, `web/static/style.css`

**Interfaces:**
- Consumes: `/api/content`, `/api/state` (Task 8), router (Task 9).
- Produces: `renderMap(el, book, state)`, `renderLand(el, chapter, state)`.

Map: a vertical path of lands. Each land shows its number, land name, chapter title, 3 level dots (filled = stars earned) and a boss mark (☠, or ✓ when defeated). Locked lands show 🔒 and aren't links. Land screen: land name + intro, links to level 1–3 (locked ones disabled, stars shown) and to the boss (boss emoji + name; locked until all levels are solved). It also shows learnMore links.

- [ ] **Step 1: Browser check first (fails):** on a fresh `.progress.json`, `#/` shows "Hello Meadow" as a link and `#/land/01-hello` lists "Level 1" enabled and "Level 2" disabled. Currently it shows only route names, so the check fails.
- [ ] **Step 2: Implement** `map.js` and the router hookup. Styling: dark theme, Go blue `#00ADD8` accents, desktop-first, readable at 375px.
- [ ] **Step 3: Browser check passes.** Edit `.progress.json` by hand to give `01-hello/1` 3★, then reload → Level 2 is enabled and the map shows 3★.
- [ ] **Step 4: Commit** `feat(web): world map and land screens`.

---

### Task 11: Puzzle levels

**Files:**
- Create: `web/static/js/level.js`, `web/static/js/code.js`
- Create: `web/static/vendor/codemirror/{codemirror.js,codemirror.css,go.js,LICENSE}` (latest 5.65.x from `https://unpkg.com/codemirror@5/lib/codemirror.js`, `…/lib/codemirror.css`, `…/mode/go/go.js`, `…/LICENSE`)
- Modify: `web/static/index.html` (classic `<script>` tags for CodeMirror before `app.js`), `web/static/js/app.js`, `web/static/style.css`

**Interfaces:**
- Consumes: `POST /api/level/{id}/{n}/check|reveal`.
- Produces: `renderLevel(el, chapter, n, state)`. `code.js` exports `showCode(el, src)` (read-only highlighted Go) and `editor(el, src, onChange)`, which returns the CodeMirror instance with Go mode, line numbers, tabs, tabSize 4. Task 12 uses `editor`.

Behaviour:
- **Widgets:**
  - predict: code plus radio choices.
  - order: the lines start shuffled, never already in the correct order. Reorder by dragging, or with ↑/↓ buttons per line for the keyboard. Show `before`/`after` code around the list.
  - spot-bug: every code line is a button with its line number.
  - fill-blank: an `<input>` for each `___`, inline in the code.
- **Checking:** "Check" sends `{attempt, wrongSoFar}`. A wrong answer adds 1 to `wrongSoFar` and shows a gentle "Not quite" message. After 3 wrong checks a "Reveal answer" button appears: it calls reveal and fills in the correct answer.
- **On success** (or reveal): show the stars earned, the explanation, the learnMore links, and "Next" (the next level, or the boss after level 3). For spot-bug, also show the `fix` line next to the buggy one. Then call `refresh()`.
- **Locked level URLs** redirect to the land screen.

- [ ] **Step 1: Browser check first (fails):** `#/level/01-hello/1` shows the code and choices, and picking the right answer shows "★★★".
- [ ] **Step 2: Vendor CodeMirror** (check that `LICENSE` is MIT and the files load with no console errors), then implement `code.js` and `level.js`.
- [ ] **Step 3: Browser check passes**, for all three chapter-1 levels:
  - 3★ on a first-try solve
  - three wrong checks → Reveal appears; revealing gives 1★ and opens the next level
  - order puzzle works with both drag-and-drop and the ↑/↓ buttons
  - at a 375px-wide viewport, every widget is usable
  - no console errors
- [ ] **Step 4: Commit** `feat(web): puzzle levels`.

---

### Task 12: Boss screen

**Files:** Create `web/static/js/boss.js`; Modify `web/static/js/app.js`, `web/static/style.css`

**Interfaces:**
- Consumes: `editor()` (Task 11), boss endpoints (Task 8), `runner.Result` JSON shape (Task 2).
- Produces: `renderBoss(el, chapter, state)`.

Behaviour:
- **Layout:** boss emoji + name + intro, the file `path` with "(or open it in your own editor)", the editor, and buttons **Run tests**, **Hint**, **View tests**, **Reset**.
- **Run tests:** disables the button, PUTs the buffer, POSTs run, then shows the result by state:
  - `shielded`: "🛡 Shielded — fix the compile errors first" plus the output in a `<pre>`.
  - `fighting`: an HP bar (failing ÷ total) labelled "<failing>/<total> tests failing", a ✓/✗ list of tests, and the output.
  - `defeated`: a victory banner, with "Next land" (or "You've finished every land!" after the last one). Calls `refresh()`.
  - `timeout`: "⏱ Your code ran too long — is there an infinite loop?" plus the output.
  - A 409 response shows "Already running…".
- **Hint:** reveals the authored hints one at a time. The last press shows "Show solution", which displays `boss.solution` in a read-only panel. The solution is never inserted into the editor.
- **View tests:** shows `boss.test` read-only.
- **Reset:** asks `confirm()`, then loads the starter.
- **Sync with disk:** a dirty flag is set on change and cleared after load/save. On window `focus`, if not dirty, GET the file and replace the buffer.
- **Locked boss URL** → redirects to the land screen.

- [ ] **Step 1: Browser check first (fails):** `#/boss/01-hello` (with all 3 levels solved) shows the editor with the starter.
- [ ] **Step 2: Implement.**
- [ ] **Step 3: Browser check passes:**
  - Run with the starter → HP 4/4 failing.
  - Paste the solution → defeated, and land 2 shows as unlocked on the map. (Until Task 13 there is no land 2; check that `unlocks.lands` in `/api/state` updates and the victory banner appears.)
  - Edit `bosses/01-hello/hello.go` with the shell while the tab isn't dirty, focus the tab → the editor shows the disk content.
  - Put `for {}` in `Hello` → timeout message within ~30s, and the map still loads during the run.
  - Break the syntax → shielded with the compiler output.
- [ ] **Step 4: Commit** `feat(web): boss screen`.

---

### Tasks 13–18: Chapters 2–7 (one task per chapter)

**Pattern for every chapter task.** The files are the same as in Task 3 under `content/<id>/`. Steps:

- [ ] **Step 1:** Write the boss test file (adapted from the LGWT chapter) and the starter. Run `go test ./content/ -run 'TestBosses/<id>'` → FAIL (missing solution).
- [ ] **Step 2:** Write the solution and `chapter.json` with the 3 puzzles listed below, plus learnMore (the LGWT chapter URL + ≥1 go.dev page).
- [ ] **Step 3:** Run `go test ./content/` → PASS (all chapters).
- [ ] **Step 4:** Browser check: the land shows on the map, unlocks after the previous boss, and one of its puzzles plays.
- [ ] **Step 5:** Commit `feat(content): chapter <n> <title>`.

| Task | ID · Title · Land | Boss | File / package | Starter compiles | API the tests pin | Boss tests (subtest → expectation) | Levels L1 · L2 · L3 |
|---|---|---|---|---|---|---|---|
| 13 | `02-integers` · Integers · Integer Hills | The Sum Sphinx 🦁 | `adder.go` / `integers` | yes (`Add` returns 0) | `Add(x, y int) int` | TestAdder: "two plus two" 4; "negatives" Add(-1,-2) = -3; "bigger numbers" Add(1000,337) = 1337. ExampleAdd prints `6` for Add(1,5) | predict (integer division `7/2`) · fill-blank (return type `int`) · spot-bug (`-` instead of `+`) |
| 14 | `03-iteration` · Iteration · Loop Forest | The Echo Wisp ✨ | `repeat.go` / `iteration` | yes (returns "") | `Repeat(character string, count int) string` | TestRepeat: "five a" ("a",5) → "aaaaa"; "three go" ("go",3) → "gogogo"; "zero" ("z",0) → "" | order (build a string in a `for` loop) · predict (`for i := range 3` with `continue`) · fill-blank (loop condition `<`) |
| 15 | `04-arrays` · Arrays & slices · Slice Mountains | The Off-by-One Ogre 👹 | `sum.go` / `arrays` | yes (0 / nil) | `Sum([]int) int`; `SumAll(...[]int) []int`; `SumAllTails(...[]int) []int` | TestSum: [1,2,3] → 6; [1..5] → 15. TestSumAll: ([1,2],[0,9]) → [3,9]. TestSumAllTails: "make the sums of some slices" ([1,2],[0,9]) → [2,9]; "safely sum empty slices" ([],[3,4,5]) → [0,9]. Compare with `slices.Equal` | predict (`s[1:3]`) · spot-bug (`i <= len(nums)` off-by-one) · order (sum with `range`) |
| 16 | `05-structs` · Structs, methods & interfaces · Struct Citadel | The Shape-Shifter 🎭 | `shapes.go` / `shapes` | **no** (`package shapes` only) | `Rectangle{Width, Height float64}`, `Circle{Radius float64}`, `Triangle{Base, Height float64}`, `Shape interface{ Area() float64 }`, `Perimeter(Rectangle) float64` | TestPerimeter: Rectangle{10,10} → 40.0. TestArea table: "Rectangle" {12,6} → 72; "Circle" {10} → 314.1592653589793; "Triangle" {12,6} → 36 | fill-blank (method receiver type) · predict (calling `Area()` through a `Shape`) · spot-bug (circle area uses `2*math.Pi*r`) |
| 17 | `06-pointers` · Pointers & errors · Pointer Swamp | The Wallet Wraith 👻 | `wallet.go` / `wallet` | **no** | `type Bitcoin int` with `String()` = `"%d BTC"`; `Wallet{balance Bitcoin}`; `(*Wallet) Deposit(Bitcoin)`, `Balance() Bitcoin`, `Withdraw(Bitcoin) error`; `var ErrInsufficientFunds = errors.New("cannot withdraw, insufficient funds")` | TestWallet: "deposit" Wallet{} + Deposit(10) → Balance 10; "withdraw with funds" {balance:20} − 10 → 10, nil error; "withdraw insufficient funds" {balance:20} − 100 → `errors.Is(err, ErrInsufficientFunds)`, balance 20 | predict (value receiver doesn't change the caller's copy → prints 0) · spot-bug (missing `*` on receiver) · fill-blank (`err != nil`) |
| 18 | `07-maps` · Maps · The Lexicon Library | The Lexicon Lich 💀 | `dictionary.go` / `dictionary` | **no** | `type Dictionary map[string]string`; `type DictionaryErr string` with `Error()`; consts `ErrNotFound` = "could not find the word you were looking for", `ErrWordExists` = "cannot add word because it already exists", `ErrWordDoesNotExist` = "cannot perform operation on word because it does not exist"; `Search(word) (string, error)`, `Add(word, def) error`, `Update(word, def) error`, `Delete(word) error` | TestSearch: known word → definition; unknown → ErrNotFound. TestAdd: new word → nil and searchable; existing → ErrWordExists, definition unchanged. TestUpdate: existing → nil, new definition; new word → ErrWordDoesNotExist. TestDelete: existing → nil, then Search → ErrNotFound; missing → ErrWordDoesNotExist | predict (`v, ok := m["x"]` on a missing key) · fill-blank (`delete(m, …)`) · order (make, add, look up, print; no `range` over a map) |

LGWT URLs: `…/go-fundamentals/{integers,iteration,arrays-and-slices,structs-methods-and-interfaces,pointers-and-errors,maps}` under `https://quii.gitbook.io/learn-go-with-tests`. Boss intros follow the "<boss> blocks the way — make <TestName> go green" style. For lands 5–7, hints should point at reading the first compiler error.

After Task 18: the header shows `★ 0 / 63` on a fresh progress file.

---

### Task 19: README, license, notices, CI

**Files:** Create `README.md`, `LICENSE`, `THIRD_PARTY_NOTICES.md`, `.github/workflows/ci.yml`, `docs/screenshot.png`

- **`LICENSE`**: MIT, `Copyright (c) 2026 Nguyen Cong Duy`.
- **`THIRD_PARTY_NOTICES.md`**: the Learn Go with Tests license copied verbatim from `https://github.com/quii/learn-go-with-tests/blob/main/LICENSE.md` (fetch it, don't retype it), noting that the boss tests are adapted from it. Plus CodeMirror (MIT, see `web/static/vendor/codemirror/LICENSE`).
- **`README.md`**:
  - what it is (one paragraph) and the screenshot
  - requirements: Go ≥ 1.24, git, a modern browser
  - the 3 commands: `git clone …`, `cd learn-golang`, `go run .`
  - where your code lives (`bosses/`) and that progress is in `.progress.json`
  - how to reset (delete both)
  - how to add a chapter (folder layout + `go test ./content/`)
  - credits
- **`ci.yml`**: on push and pull_request; matrix `ubuntu-latest`, `macos-latest`, `windows-latest`; `actions/setup-go` with `go-version-file: go.mod`; steps `go vet ./...` and `go test ./...`.

- [ ] **Step 1: Check first:** `test -f LICENSE && test -f THIRD_PARTY_NOTICES.md && grep -q "go run ." README.md` → fails.
- [ ] **Step 2: Write the files.** Take the screenshot with Playwright (the map with some progress).
- [ ] **Step 3: Verify:** the check above passes. `go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go build ./...` → clean. `python3 -c 'import yaml,sys; yaml.safe_load(open(".github/workflows/ci.yml"))'` passes, if PyYAML is installed; otherwise review the YAML by eye.
- [ ] **Step 4: Commit** `docs: README, license, notices and CI`.

---

### Task 20: End-to-end verification against the spec

**Files:** none expected. Fixes found here go through superpowers:systematic-debugging, each with its own failing test first.

- [ ] **Step 1:** Run `go vet ./... && go test ./...` (full, not `-short`) → all PASS. Record the timing of the content checks.
- [ ] **Step 2:** Fresh state (`rm -rf bosses .progress.json`), then `go run . -no-open`. Run the spec's Verification list with the Playwright tools and `curl`:
  1. world map → play land 1's three puzzles → boss: starter is red with full HP → solution is green → land 2 unlocks → restart the program → progress is kept
  2. a land 5 boss with an untouched starter → shielded with compiler errors → declare the types → the HP bar appears
  3. three wrong puzzle checks → Reveal appears → revealing stores 1★ and unlocks the next level
  4. editing the boss file in an external editor → Run tests uses the disk version
  5. infinite loop → timeout message, and the game stays responsive
  6. `curl` without the token → 401; with a foreign `Origin` → 403; with `Host: evil.example` → 403
  7. every Review Focus item, end to end
- [ ] **Step 3:** Clone the branch into a temp dir and run `go run . -no-open` there → it starts. This proves a fresh clone works with only Go installed: no Node, no generated files missing from git.
- [ ] **Step 4:** If anything was fixed, commit `fix: …` per fix.

---

## After the last task

One final whole-branch review by a fresh reviewer on the most capable model. Handle its findings with superpowers:receiving-code-review. Then **ask the user before creating the GitHub repo** (`ncongduy/learn-golang` is the assumed name). Then `git push -u origin ai/gopher-adventure` and `gh pr create`. The PR body covers: summary, "Rulings I made" (the deviations above + spec "Calls I made"), "Deferred minors" (e.g. Windows/macOS manual play-test if not done), and the checks to run before and after merge.
