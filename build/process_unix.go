//go:build unix

package build

import (
	"os/exec"
	"syscall"
)

// alone starts the command in a session of its own, so nothing it starts can
// ask in the terminal the app came from, where no one looks. Stopping it
// stops all of them.
func alone(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
}
