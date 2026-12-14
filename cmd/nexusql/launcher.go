package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// fromMenu marks a start from the apps menu, where nobody sees what is printed.
const fromMenu = "NEXUSQL_FROM_MENU"

//go:embed launcher.png
var launcherIcon []byte

// launcherFiles are the apps menu entry and its icon, in this user's own folders.
func launcherFiles() (entry, icon string) {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", ""
		}
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "applications", "nexusql.desktop"),
		filepath.Join(data, "icons", "hicolor", "128x128", "apps", "nexusql.png")
}

func desktopEntry(exe string) string {
	// Quoting as the desktop entry spec asks: for the argument, then for the string.
	quoted := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`).Replace(exe)
	return `[Desktop Entry]
Type=Application
Name=NexusQL
GenericName=SQL Data Studio
Comment=Browse, edit and compare SQL databases
Exec=env ` + fromMenu + `=1 "` + quoted + `"
Icon=nexusql
Terminal=false
Categories=Development;Database;
Keywords=sql;database;postgres;mysql;mariadb;sqlite;
StartupNotify=false
`
}

// runAddLauncher puts NexusQL in this user's apps menu.
func runAddLauncher(out io.Writer) int {
	if runtime.GOOS != "linux" {
		fmt.Fprintln(out, "The apps menu entry is for Linux desktops.")
		return 1
	}
	exe, err := executable()
	if err == nil {
		entry, icon := launcherFiles()
		if err = writeUnder(icon, launcherIcon); err == nil {
			err = writeUnder(entry, []byte(desktopEntry(exe)))
		}
	}
	if err != nil {
		fmt.Fprintln(out, "Could not add NexusQL to the apps menu:", err)
		return 1
	}
	fmt.Fprintln(out, "NexusQL is in your apps menu.")
	return 0
}

func writeUnder(path string, data []byte) error {
	if path == "" {
		return os.ErrNotExist
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// removeLauncher takes the apps menu entry away, where there is one.
func removeLauncher() {
	if runtime.GOOS != "linux" {
		return
	}
	entry, icon := launcherFiles()
	_ = os.Remove(entry)
	_ = os.Remove(icon)
}

// notifyFromMenu shows a message on the desktop when NexusQL was opened from the apps menu.
func notifyFromMenu(title, text string) {
	if os.Getenv(fromMenu) != "" {
		_ = exec.Command("notify-send", "--app-name=NexusQL", "--icon=nexusql", title, text).Run()
	}
}
