//go:build !windows

package runner

import (
	"os/exec"
	"syscall"
)

// prepare puts the command in its own process group so that cancelling it
// also kills the compiled test binary it starts.
func prepare(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
