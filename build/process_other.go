//go:build !unix

package build

import "os/exec"

// alone leaves the command as it is.
func alone(command *exec.Cmd) {}
