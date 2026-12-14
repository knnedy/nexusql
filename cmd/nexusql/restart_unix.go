//go:build !windows

package main

import (
	"os"
	"syscall"
)

// restart becomes the updated binary, in the same terminal and with the same arguments.
func restart(exe string) error {
	return syscall.Exec(exe, append([]string{exe}, os.Args[1:]...), append(os.Environ(), restarted+"=1"))
}
