// Package runner runs a boss's real `go test` and turns the result into a
// game state.
package runner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// Run runs `go test -json -count=1 -timeout=<timeout> .` in dir.
// The error is only for failing to start `go`; test failures are in Result.
func Run(ctx context.Context, dir string, timeout time.Duration) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout+killGrace)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-count=1", "-timeout="+timeout.String(), ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	prepare(cmd)
	cmd.WaitDelay = 2 * time.Second

	runErr := cmd.Run()
	var exitErr *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exitErr) && ctx.Err() == nil {
		return Result{}, fmt.Errorf("running go test: %w", runErr)
	}

	p := parse(stdout.Bytes())
	r := Result{Tests: p.leafTests(), Output: p.allOut.String()}
	switch {
	case ctx.Err() != nil || strings.Contains(r.Output, "panic: test timed out after"):
		r.State = TimedOut
	case p.shielded || p.events == 0:
		r.State = Shielded
		r.Tests = nil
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
	buildOut strings.Builder
	allOut   strings.Builder
	passed   map[string]bool // final status per test name
}

func parse(out []byte) *parsed {
	p := &parsed{passed: map[string]bool{}}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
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
		case "pass", "fail":
			if e.Test != "" {
				p.passed[e.Test] = e.Action == "pass"
			} else if e.FailedBuild != "" {
				p.shielded = true
			}
		}
	}
	return p
}

func (p *parsed) leafTests() []Test {
	var tests []Test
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
