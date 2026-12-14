package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/knnedy/nexusql/internal/projects"
)

type uninstaller struct {
	in        io.Reader
	out       io.Writer
	exe       string
	secrets   projects.Secrets
	removeExe func(exe string) error
	underSudo bool // sudo would point ~ and the keychain at root's, not the user's
}

func runUninstall(u uninstaller) int {
	if u.underSudo {
		fmt.Fprintln(u.out, "Run `nexusql uninstall` without sudo: it deletes your own saved projects, then says how to remove the binary.")
		return 1
	}
	fmt.Fprintf(u.out, "This removes NexusQL (%s).\nAlso delete your saved projects and their passwords? [y/N] ", u.exe)
	answer, _ := bufio.NewReader(u.in).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a == "y" || a == "yes" {
		if err := projects.RemoveAll(u.secrets); err != nil {
			fmt.Fprintln(u.out, "\nStopped, and kept the binary:", err)
			return 1
		}
		fmt.Fprintln(u.out, "Deleted your saved projects and their passwords.")
	} else {
		fmt.Fprintln(u.out, "Kept your saved projects in ~/.nexusql.")
	}

	removeLauncher()
	err := u.removeExe(u.exe)
	switch {
	case errors.Is(err, fs.ErrPermission) && runtime.GOOS == "windows":
		fmt.Fprintf(u.out, "Finish from a terminal opened as administrator: del \"%s\"\n", u.exe)
		return 1
	case errors.Is(err, fs.ErrPermission):
		fmt.Fprintf(u.out, "Finish with: sudo rm %s\n", u.exe)
		return 1
	case err != nil:
		fmt.Fprintln(u.out, "Could not remove the binary:", err)
		return 1
	}
	fmt.Fprintln(u.out, "NexusQL is uninstalled.")
	return 0
}

// removeExe deletes the running binary. Windows will not delete a running program, but
// renames it; a shell started now deletes it once this process has exited.
func removeExe(exe string) error {
	if runtime.GOOS != "windows" {
		return os.Remove(exe)
	}
	// Installed by nexusql-setup.exe: its uninstaller also takes the icons and the PATH entry.
	if setup := filepath.Join(filepath.Dir(exe), "uninstall.exe"); fileExists(setup) {
		return exec.Command(setup, "/S").Start()
	}
	old := exe + ".old"
	if err := os.Rename(exe, old); err != nil {
		return err
	}
	return exec.Command("cmd", "/C", `ping -n 3 127.0.0.1 >nul & del /f /q "`+old+`"`).Start()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// underSudo reports a root process started by sudo for another user.
func underSudo() bool { return os.Geteuid() == 0 && os.Getenv("SUDO_USER") != "" }
