# Gopher Adventure — learn Go by playing (design)

## Context

The user wants a website where people learn Go by playing a game. References:
- **Learn Go with Tests** (LGWT, MIT-licensed): chapter order and the red→green loop (write failing test → make it pass → refactor).
- **KubeRusted**: browser game teaching Kubernetes — ordered layers, drag-and-drop levels, quiz bosses, typed recall, stars, replay never lowers score.

`/home/ncd/workspace/learn-golang` is empty and not a git repo. Today: 2026-12-01.

## Decisions made with the user

| Topic | Decision |
|---|---|
| Audience / why | **Public learners.** Success = people find it, play it, come back. |
| Core loop | **Mix:** each chapter = a few quick puzzle levels + a **boss** where the player writes real Go until tests pass. |
| Accounts | **None.** Progress saved locally. No leaderboard. |
| Theme | **Gopher adventure:** a gopher travels through lands (one chapter = one land); each boss is a named creature ("the Off-by-One Ogre blocks the pass — make TestSum go green"). |
| Where code runs | **Real Go compiler on the player's machine.** Player clones the repo and runs the game locally. |
| Boss editor | **Both, same file:** in-game editor edits a real `.go` file in the clone; player may use VS Code/GoLand instead; "Run tests" uses what's on disk. |
| Boss starters | **Grow by land:** lands 1–4 starters compile (player fills function bodies); lands 5–7 give only the test file + `package` line — compiler errors push the player to write structs/interfaces/error values. While it won't compile, the boss is **shielded** and the game shows the compiler errors. |
| License | **MIT** for the whole repo; LGWT's MIT notice and gopher art credit ship alongside. |

Summary the user accepted without correction: chapter order follows LGWT; first release = 7 chapters; puzzle types predict-output / order-lines / spot-the-bug / fill-the-blank; up to 3 stars per level; replay never lowers score; chapters unlock in order; each level ends with a short explanation + links to the LGWT chapter and go.dev.

## Approaches considered (for running boss code)

- **A. Go interpreter (Yaegi) compiled to WebAssembly, in browser** — static site, free hosting; partial stdlib, non-real compiler errors. *Not chosen.*
- **B. Real Go compiler compiled to WebAssembly, in browser** — static; big download, slow compiles, hobby projects pinned to old Go. *Not chosen.*
- **C. Hosted sandbox server running `go test`** — exact Go; hosting cost grows with players, abuse protection, ops. *Not chosen.*
- **D. (Chosen by user) Run locally:** clone → `go run .` → game opens in the browser at localhost; boss runs real `go test` on the player's machine. Real compiler, real errors, no hosting cost, no sandbox needed (player's own code on own machine). Prerequisite (Go installed) matches LGWT's chapter 1 "Install Go".
- Dropped early: proxying the official Go Playground API (not meant for third-party sites, could be cut off).

## Goals

1. `git clone` → `go run .` → browser opens on the world map. Players need only **Go, git and a browser** — no Node, no Docker.
2. 7 lands (LGWT Go Fundamentals): 1 Hello, World · 2 Integers · 3 Iteration · 4 Arrays & slices · 5 Structs, methods & interfaces · 6 Pointers & errors · 7 Maps.
3. Each land: short story intro (2–3 lines), **3 puzzle levels**, then **1 boss**.
4. Boss = LGWT loop: locked test file, starter file the player edits, "Run tests" runs real `go test`, results shown as boss HP.
5. Every piece of teaching content is machine-checked (see Content checks) — wrong answers never ship.
6. Adding a chapter = adding content files only, no engine code.

## Non-goals (first release)

Accounts, leaderboard, hosted website (GitHub README is the front door; a hosted puzzles-only demo may come later), timed/compete mode, mobile-first layout (desktop-first; puzzles should still work on a phone), languages other than English, LGWT chapters beyond Maps (concurrency, generics, app-building), sandboxing.

## Anti-goals (failure even if it "works")

- Teaching something wrong (an answer key or explanation that real Go contradicts).
- The local server becoming an attack vector (any website the player visits could otherwise POST code to localhost and have it executed).
- Requiring anything beyond Go + git + a browser.
- A player stuck on a boss with no way forward.
- Copying KubeRusted's names, art or level text — mechanics inspire, content is original.

## Design

### How it's played

```
 World map ──► Land intro ──► Level 1 ─► Level 2 ─► Level 3 ─► BOSS ──► next land unlocks
```

- **Unlocking:** land 1 open at start. Levels in a land unlock in order; boss unlocks when all 3 levels are solved (any stars); next land unlocks when the boss is defeated.
- **One puzzle per level** (7 lands × 3 levels × 3★ = 63★ max).
- **Stars (puzzles):** solved on 1st check = 3★, 2nd = 2★, later = 1★. Replay keeps the best.
- **Stuck on a puzzle:** after 3 wrong checks a "Reveal answer" button appears; revealing gives 1★ and counts as solved.
- **After each level:** short explanation + "Learn more" links (LGWT chapter, go.dev docs).
- **Boss:** no stars. States: **shielded** (doesn't compile → show compiler errors, no HP bar) → **fighting** (HP bar = failing tests / total, subtests count) → **defeated** (`go test` passes). 1–3 progressive hints; the **last hint shows the full reference solution** — the player still has to put it in and get the tests passing (no skipping a boss). "Reset to starter" button. The locked test file is viewable read-only in the game.

### Puzzle types (data shapes)

| Type | Player does | Data |
|---|---|---|
| `predict` | picks the program's output | `code`, `choices[]`, `answer` |
| `order` | drags lines into correct order (keyboard up/down alternative) | `lines[]` in correct order (shuffled at play time) |
| `spot-bug` | clicks the buggy line | `code`, `bugLine`, `fix` (shown after) |
| `fill-blank` | types into `___` gaps | `code` with `___`, `answers[][]` (accepted variants per gap) |

Answer checking happens in the browser (local single-player game; cheating only cheats yourself).

### Screens (sketch)

```
 World map                              ★ 14 / 63
 ───────────────────────────────────────────────
  🐹──●──●──●──☠✓   1 Hello Meadow
       ●──●──○──☠    2 Integer Hills
       🔒            3 Loop Forest
       🔒            4 Slice Mountains ...

 Boss screen
  ☠ The Off-by-One Ogre   HP ███████░░░ 2/3 tests failing
  ┌ bosses/04-arrays/sum.go ─────────────┐
  │ func Sum(nums []int) int { ... }     │   [Hint 1/2]
  └──────────────────────────────────────┘   [Reset]
  [Run tests]   ✗ TestSum/empty  ✓ TestSum/five
  (raw go test output panel for compiler errors)
```

### Architecture

One Go program (stdlib only) that embeds the web UI and content and serves them on loopback.

```
learn-golang/
  go.mod                 # root module; go build/vet/test ./... must pass
  main.go                # start server, print URL, try to open browser
  internal/server/       # HTTP routes + security checks
  internal/runner/       # runs go test -json for one boss, timeout, parse results
  internal/progress/     # read/write progress file
  internal/content/      # load + validate chapter data (embedded)
  web/                   # embedded static UI: HTML/CSS/vanilla JS modules, vendored editor, art
  content/NN-slug/       # chapter.json + boss starter/test/solution (embedded)
  bosses/                # PLAYER WORKSPACE: nested module (own go.mod), git-ignored,
                         # created from embedded starters on first visit
  .progress.json         # git-ignored
  docs/superpowers/specs/2026-12-01-gopher-adventure-design.md
```

- **Boss files:** canonical starter, test and reference solution ship inside `content/` in a form the root module does not compile (e.g. under `testdata/` or a non-`.go` extension — builder's call). Player workspace `bosses/NN-slug/` is a separate nested module so starter code never breaks the game's own build, and it's git-ignored so `git pull` updates never conflict with player code.
- **Locked tests:** before every run, the runner rewrites the boss's `_test.go` from the embedded canonical copy.
- **Runner:** `go test -json` in the boss folder, one run at a time, timeout ~30 s (kill whole process tree; show "ran too long — infinite loop?"). Parse per-test pass/fail for the HP bar; on build failure show the raw compiler output. Minimum Go version in `go.mod` must support build-output events in `-json` (builder confirms which version, believed 1.24+).
- **Editor sync:** boss screen loads the file from disk on open and on window focus (when no unsaved edits); "Run tests" saves the buffer to disk first, then runs.
- **API (JSON):** `GET /api/content`, `GET|PUT /api/progress`, `GET|PUT /api/boss/{id}/file`, `POST /api/boss/{id}/run`, `POST /api/boss/{id}/reset`.
- **Security (must-have):** listen on `127.0.0.1` only; reject requests whose `Host` isn't `127.0.0.1:<port>`/`localhost:<port>` (DNS rebinding); reject cross-origin `Origin`; require a random per-start token (e.g. in the opened URL, exchanged for a `SameSite=Strict` cookie). Mechanism details are builder's call; all four properties are required and tested.
- **Progress file:** `.progress.json` at repo root: `{version, levels: {id: bestStars}, bosses: {id: defeated}}` (a revealed puzzle is stored as 1★).
- **Startup:** default port with fallback to a free one; print the tokenised URL; try to open the browser (xdg-open / open / Windows equivalent). Targets Linux, macOS, Windows.
- **Cross-platform checks:** a GitHub Actions workflow runs `go vet` + `go test ./...` on ubuntu/macos/windows (runs once the repo is on GitHub). Locally on this Linux machine: `GOOS=windows go vet ./...` and `GOOS=darwin go build ./...`. Full Windows/macOS manual play-test is best-effort, listed under "Deferred minors" if not done.

### Content checks (Go tests in the root module)

- Every `chapter.json` parses; ids unique; known puzzle types; required fields present.
- `predict`: snippet actually run with `go run`; stdout must equal the stored answer.
- `order`: correctly ordered lines compile (and, if a full program, produce the stored expected output).
- `spot-bug`: the fixed program compiles and its behaviour differs from the buggy one (checked via expected output or a small test).
- `fill-blank`: every accepted answer variant produces a program that compiles (and gives the expected output if one is stored).
- Boss, lands 1–4: starter + test **compiles and fails**. Lands 5–7: starter + test **fails** (compile failure expected). All lands: solution + test **passes**.

### Content & credits

- Repo `LICENSE`: MIT. LGWT's MIT notice included (e.g. `THIRD_PARTY_NOTICES`), plus gopher art credit if used.
- Boss tests adapted from LGWT (MIT) — credit in README and in each land's "Learn more". Puzzles, story and explanations are original.
- Boss per land (from LGWT): Hello(name, language) · Add · Repeat · Sum/SumAll/SumAllTails · Shape (Rectangle/Circle/Triangle Area, Perimeter) · Wallet (Deposit/Withdraw/Balance, ErrInsufficientFunds) · Dictionary (Search/Add/Update/Delete with errors).
- Gopher art: Go gopher (Renée French, CC BY 4.0) with credit, or original SVG — builder's call. Land/boss names: playful, short; builder/content author writes them.
- README: what it is, GIF/screenshot, the 3 commands, requirements, credits, how to add a chapter.

### Calls I made (not discussed with the user — check these)

English only; desktop-first; no hosted site in v1 (README is the front door); progress in a git-ignored file in the clone; answer checking in the browser; one puzzle per level; reveal-after-3-wrong rule; last boss hint = full solution; strict unlock order; 4 puzzle types; stdlib-only Go server + vanilla JS (no Node for players); security model (loopback + Host + Origin + token); CI matrix; minimum Go version chosen by builder (≥ the version with `go test -json` build-output events).

### Left to the builder

Exact JSON schema, editor library (vendored, MIT-compatible, Go highlighting, no Node for players), drag-and-drop implementation, art, land/boss names and story text, port number, token mechanism, end-to-end test tooling (dev-only Node is acceptable if players never need it).

## Delivery

- Work on branch `ai/gopher-adventure` (never commit to main). Plan via `superpowers:writing-plans`; execute inline, TDD per task.
- Finish with a PR via `gh` — **no GitHub remote exists yet**; ask the user before creating one.
- Local toolchain at design time: Go 1.26.3.

## Verification (end-to-end)

- `go vet ./... && go test ./...` at the root (includes security, runner, progress and content checks).
- `go run .` → browser opens world map; play land 1's three puzzles; open boss, run tests with starter (red, HP full), paste solution (green, boss defeated), land 2 unlocks; restart the program → progress kept.
- Land 5+ boss with untouched starter → boss shown as shielded with compiler errors; after declaring the types → HP bar appears.
- 3 wrong puzzle checks → "Reveal answer" appears; revealing stores 1★ and unlocks the next level.
- Edit the boss file in an external editor → Run tests uses the disk version.
- Infinite-loop code → timeout message, game still responsive.
- Security: `curl` without token → 401/403; with a foreign `Origin` → rejected; with `Host: evil.example` → rejected.
- Drive the UI with the Playwright browser tools for the smoke run.
