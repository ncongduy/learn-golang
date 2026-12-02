package runner

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func runFixture(t *testing.T, name string, timeout time.Duration) Result {
	t.Helper()
	r, err := Run(context.Background(), "testdata/"+name, timeout)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return r
}

func TestRunPassIsDefeated(t *testing.T) {
	r := runFixture(t, "pass", 20*time.Second)
	if r.State != Defeated {
		t.Errorf("State = %q, want %q\noutput:\n%s", r.State, Defeated, r.Output)
	}
	want := []Test{{"TestAdd/one", true}, {"TestAdd/two", true}}
	if !slices.Equal(r.Tests, want) {
		t.Errorf("Tests = %v, want %v", r.Tests, want)
	}
}

func TestRunFailIsFighting(t *testing.T) {
	r := runFixture(t, "fail", 20*time.Second)
	if r.State != Fighting {
		t.Errorf("State = %q, want %q\noutput:\n%s", r.State, Fighting, r.Output)
	}
	want := []Test{{"TestAdd/positive", false}, {"TestAdd/zero", true}}
	if !slices.Equal(r.Tests, want) {
		t.Errorf("Tests = %v, want %v (parent TestAdd must be absent)", r.Tests, want)
	}
	if !strings.Contains(r.Output, "got -1 want 5") {
		t.Errorf("Output lacks the failure message:\n%s", r.Output)
	}
}

func TestRunNoCompileIsShielded(t *testing.T) {
	r := runFixture(t, "nocompile", 20*time.Second)
	if r.State != Shielded {
		t.Errorf("State = %q, want %q\noutput:\n%s", r.State, Shielded, r.Output)
	}
	if !strings.Contains(r.Output, "undefined: Add") {
		t.Errorf("Output lacks the compiler error:\n%s", r.Output)
	}
	if len(r.Tests) != 0 {
		t.Errorf("Tests = %v, want none", r.Tests)
	}
}

func TestRunLoopTimesOut(t *testing.T) {
	start := time.Now()
	r := runFixture(t, "loop", 2*time.Second)
	if elapsed := time.Since(start); elapsed > 30*time.Second {
		t.Errorf("Run took %v, want < 30s", elapsed)
	}
	if r.State != TimedOut {
		t.Errorf("State = %q, want %q\noutput:\n%s", r.State, TimedOut, r.Output)
	}
	// No test binary from the loop fixture may outlive the run. The pattern is
	// anchored to the binary's path so it can't match a shell whose command
	// line merely mentions the name.
	if out, err := exec.Command("pgrep", "-f", `^[^ ]*/fixture\.test( |$)`).Output(); err == nil {
		t.Errorf("test binary still running: %s", out)
	}
}

// A print inside an endless loop must not flood the game with output: the
// run stops early and keeps only a bounded amount of it.
func TestRunOutputFloodIsStoppedAndCapped(t *testing.T) {
	start := time.Now()
	r := runFixture(t, "spam", 20*time.Second)
	if elapsed := time.Since(start); elapsed > 15*time.Second {
		t.Errorf("Run took %v, want it stopped well before the 20s test timeout", elapsed)
	}
	if r.State != TimedOut {
		t.Errorf("State = %q, want %q", r.State, TimedOut)
	}
	if len(r.Output) > 128<<10 {
		t.Errorf("Output is %d bytes, want at most 128 KiB", len(r.Output))
	}
	if !strings.Contains(r.Output, "debugging the loop") {
		t.Errorf("Output lost the program's own lines:\n%.300s", r.Output)
	}
}

// A panic while the package initialises kills the test binary before any
// test runs: the result must still be a fight with an empty (not null) test
// list and the panic in the output.
func TestRunInitPanicIsFightingWithEmptyTests(t *testing.T) {
	r := runFixture(t, "initpanic", 20*time.Second)
	if r.State != Fighting {
		t.Errorf("State = %q, want %q\noutput:\n%s", r.State, Fighting, r.Output)
	}
	if r.Tests == nil || len(r.Tests) != 0 {
		t.Errorf("Tests = %#v, want an empty, non-nil list", r.Tests)
	}
	if !strings.Contains(r.Output, "panic") {
		t.Errorf("Output lacks the panic:\n%s", r.Output)
	}
}

// log.Fatal ends the test binary in the middle of a test, which then never
// reports pass or fail: it must count as failed rather than vanish.
func TestRunInterruptedTestCountsAsFailed(t *testing.T) {
	r := runFixture(t, "fatal", 20*time.Second)
	if r.State != Fighting {
		t.Errorf("State = %q, want %q\noutput:\n%s", r.State, Fighting, r.Output)
	}
	want := []Test{{"TestAdd/one", true}, {"TestAdd/two", false}}
	if !slices.Equal(r.Tests, want) {
		t.Errorf("Tests = %v, want %v", r.Tests, want)
	}
}
