//go:build windows

package runner

import (
	"os/exec"
	"strconv"
)

// prepare makes cancelling the command kill its whole process tree,
// including the compiled test binary it starts.
func prepare(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	}
}
