package main

import (
	"os"
	"os/exec"
)

// restart starts the updated binary in the same console; Windows cannot replace a process.
func restart(exe string) error {
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Env = append(os.Environ(), restarted+"=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Start()
}
