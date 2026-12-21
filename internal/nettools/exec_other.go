//go:build !windows

package nettools

import "os/exec"

func hideCmdWindow(cmd *exec.Cmd) {}
