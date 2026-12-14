package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/knnedy/nexusql/internal/projects"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	startsWithin = 8 * time.Second // a server that cannot start says so well before this
	maxLog       = 1 << 20
)

func main() {
	var err error
	switch args := os.Args[1:]; {
	case len(args) == 2 && args[0] == "-add-to-path":
		err = editPath(args[1], withDir)
	case len(args) == 2 && args[0] == "-remove-from-path":
		err = editPath(args[1], withoutDir)
	case len(args) == 1 && args[0] == "-forget-projects":
		err = projects.RemoveAll(projects.Keychain())
	default:
		if err = start(args); err != nil {
			text, _ := windows.UTF16PtrFromString(err.Error())
			title, _ := windows.UTF16PtrFromString("NexusQL did not start")
			_, _ = windows.MessageBox(0, text, title, windows.MB_OK|windows.MB_ICONERROR|windows.MB_SETFOREGROUND)
		}
	}
	if err != nil {
		os.Exit(1)
	}
}

// start runs nexusql.exe from this folder, hidden, and reports what it said if it fails.
func start(args []string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	out, err := openLog()
	if err != nil {
		return err
	}
	defer out.Close()
	from, err := out.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	cmd := exec.Command(filepath.Join(filepath.Dir(self), "nexusql.exe"), args...)
	cmd.Stdout, cmd.Stderr = out, out
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	if err := cmd.Start(); err != nil {
		return err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err = <-ended:
	case <-time.After(startsWithin):
		return nil
	}
	if err == nil {
		return nil // it was running already, and opened the browser on that one
	}
	said, _ := io.ReadAll(io.NewSectionReader(out, from, 4096))
	if text := strings.TrimSpace(string(said)); text != "" {
		return errors.New(text)
	}
	return err
}

// openLog keeps what the hidden console would have shown, in ~/.nexusql/nexusql.log.
func openLog() (*os.File, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, ".nexusql")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	name := filepath.Join(dir, "nexusql.log")
	if info, err := os.Stat(name); err == nil && info.Size() > maxLog {
		_ = os.Remove(name)
	}
	return os.OpenFile(name, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
}

// editPath changes this user's PATH and keeps its registry type, so %VARS% in it still work.
func editPath(dir string, edit func(path, dir string) string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	path, kind, err := key.GetStringValue("Path")
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	next := edit(path, dir)
	if next == path {
		return nil
	}
	if kind == registry.SZ {
		return key.SetStringValue("Path", next)
	}
	return key.SetExpandStringValue("Path", next)
}
