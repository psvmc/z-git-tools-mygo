//go:build !windows

package subprocess

import "os/exec"

func hideConsole(cmd *exec.Cmd) {}
