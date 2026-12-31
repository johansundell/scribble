package main

import "os/exec"

// detach does nothing: on Windows, a process goes on when its parent ends.
func detach(*exec.Cmd) {}
