// Package runner runs a boss's real `go test` and turns the result into a
// game state.
package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// State is how the fight against a boss stands after a run.
type State string

const (
	Shielded State = "shielded" // the code does not compile
	Fighting State = "fighting" // it compiles, some tests fail
	Defeated State = "defeated" // every test passes
	TimedOut State = "timeout"  // the tests ran too long
)

// Test is one leaf test (a test without subtests, or a subtest).
type Test struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
}

// Result is the outcome of one run.
type Result struct {
	State  State  `json:"state"`
	Tests  []Test `json:"tests"` // leaf tests only, sorted by name
	Output string `json:"output"`
}

// killGrace is how long after the test timeout the whole process tree is
// killed, leaving room for compiling.
const killGrace = 10 * time.Second

// floodLimit stops a run whose code prints without end (a print inside an
// endless loop), before the output swamps the game and the browser.
const floodLimit = 4 << 20

// Run runs `go test -json -count=1 -timeout=<timeout> .` in dir.
// The error is only for failing to start `go`; test failures are in Result.
func Run(ctx context.Context, dir string, timeout time.Duration) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout+killGrace)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-count=1", "-timeout="+timeout.String(), ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}
	var stderr clipped
	cmd.Stderr = &stderr
	prepare(cmd)
	cmd.WaitDelay = 2 * time.Second

	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("running go test: %w", err)
	}
	p := parse(stdout, cancel)
	runErr := cmd.Wait()
	var exitErr *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exitErr) && ctx.Err() == nil {
		return Result{}, fmt.Errorf("running go test: %w", runErr)
	}

	r := Result{Tests: p.leafTests(), Output: p.allOut.String()}
	switch {
	case p.flooded:
		r.State = TimedOut
		r.Output = fmt.Sprintf("Stopped: your code printed more than %d MB. Is there a print inside a loop that never ends?\n\n", floodLimit>>20) + r.Output
	case ctx.Err() != nil || p.timedOut:
		r.State = TimedOut
	case p.shielded || p.events == 0:
		r.State = Shielded
		r.Tests = []Test{}
		r.Output = p.buildOut.String()
		if r.Output == "" {
			r.Output = p.allOut.String() + stderr.String()
		}
	case runErr == nil && len(r.Tests) > 0 && allPassed(r.Tests):
		r.State = Defeated
	default:
		r.State = Fighting
	}
	return r, nil
}

// event is the subset of a `go test -json` line the runner needs.
type event struct {
	Action      string
	Test        string
	Output      string
	FailedBuild string
}

type parsed struct {
	events   int
	shielded bool
	timedOut bool // the test binary hit -timeout
	flooded  bool // the run printed more than floodLimit
	buildOut strings.Builder
	allOut   clipped
	passed   map[string]bool // final status per test name
}

// parse reads `go test -json` output as it arrives. If the run prints more
// than floodLimit, it calls stop and reads no further.
func parse(out io.Reader, stop func()) *parsed {
	p := &parsed{passed: map[string]bool{}}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	read := 0
	for sc.Scan() {
		if read += len(sc.Bytes()); read > floodLimit {
			p.flooded = true
			break
		}
		var e event
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			continue
		}
		p.events++
		switch e.Action {
		case "build-output":
			p.buildOut.WriteString(e.Output)
		case "build-fail":
			p.shielded = true
		case "output":
			p.allOut.WriteString(e.Output)
			if strings.HasPrefix(e.Output, "panic: test timed out after") {
				p.timedOut = true
			}
		case "run":
			// Failed until it reports: a test cut short (log.Fatal, a
			// crash) never sends pass or fail.
			if e.Test != "" {
				p.passed[e.Test] = false
			}
		case "pass", "fail":
			if e.Test != "" {
				p.passed[e.Test] = e.Action == "pass"
			} else if e.FailedBuild != "" {
				p.shielded = true
			}
		}
	}
	if errors.Is(sc.Err(), bufio.ErrTooLong) {
		p.flooded = true // one endless line, e.g. Print without a newline
	}
	if p.flooded {
		stop()
		_, _ = io.Copy(io.Discard, out) // let the killed process's pipe drain
	}
	return p
}

// clipped keeps the start and the end of a text that may be huge, and
// notes how much of the middle it dropped.
type clipped struct {
	head, tail []byte
	dropped    int
}

const clipHead, clipTail = 48 << 10, 16 << 10

func (c *clipped) Write(b []byte) (int, error) {
	c.WriteString(string(b))
	return len(b), nil
}

func (c *clipped) WriteString(s string) {
	if room := clipHead - len(c.head); room > 0 {
		n := min(room, len(s))
		c.head = append(c.head, s[:n]...)
		s = s[n:]
	}
	c.tail = append(c.tail, s...)
	if len(c.tail) > 2*clipTail { // compact now and then, not on every write
		over := len(c.tail) - clipTail
		c.dropped += over
		c.tail = append(c.tail[:0], c.tail[over:]...)
	}
}

func (c *clipped) String() string {
	tail := c.tail
	dropped := c.dropped
	if over := len(tail) - clipTail; over > 0 {
		dropped += over
		tail = tail[over:]
	}
	if dropped == 0 {
		return string(c.head) + string(tail)
	}
	return fmt.Sprintf("%s\n… %d bytes of output cut …\n%s", c.head, dropped, tail)
}

func (p *parsed) leafTests() []Test {
	tests := []Test{} // never nil: the browser expects a list
	for name, ok := range p.passed {
		if !p.hasChildren(name) {
			tests = append(tests, Test{Name: name, Passed: ok})
		}
	}
	sort.Slice(tests, func(i, j int) bool { return tests[i].Name < tests[j].Name })
	return tests
}

func (p *parsed) hasChildren(name string) bool {
	for other := range p.passed {
		if strings.HasPrefix(other, name+"/") {
			return true
		}
	}
	return false
}

func allPassed(tests []Test) bool {
	for _, t := range tests {
		if !t.Passed {
			return false
		}
	}
	return true
}
