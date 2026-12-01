package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/knnedy/nexusql/internal/selfupdate"
)

// executable is the path of the running binary, symlinks resolved.
func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// asAdmin says how to rerun a command with rights over the binary's folder.
func asAdmin(command string) string {
	if runtime.GOOS == "windows" {
		return "run `nexusql " + command + "` from a terminal opened as administrator"
	}
	return "run: sudo nexusql " + command
}

func runUpdate(ctx context.Context, out io.Writer, u selfupdate.Updater) int {
	exe, err := executable()
	if err != nil {
		fmt.Fprintln(out, "Could not find the running binary:", err)
		return 1
	}
	fmt.Fprintln(out, "Checking for a newer NexusQL…")
	res, err := u.Update(ctx, Version, exe)
	switch {
	case errors.Is(err, selfupdate.ErrNeedsAdmin):
		fmt.Fprintf(out, "NexusQL %s is out, but %s needs administrator rights to change; %s\n", res.To, exe, asAdmin("update"))
		return 1
	case err != nil:
		fmt.Fprintln(out, "Update failed:", err)
		return 1
	case !res.Updated:
		fmt.Fprintf(out, "NexusQL %s is the latest version.\n", res.To)
	default:
		fmt.Fprintf(out, "Updated NexusQL %s → %s. Restart it if it is running.\n", res.From, res.To)
	}
	return 0
}
