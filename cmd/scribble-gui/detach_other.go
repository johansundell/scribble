//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// detach gives cmd a session of its own: macOS may end the processes in this
// one's group when this app quits.
func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
