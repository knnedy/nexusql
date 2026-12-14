package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAppsMenuEntryComesAndGoes(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux desktops only")
	}
	_, k := saved(t)
	data := os.Getenv("XDG_DATA_HOME")
	other := filepath.Join(data, "applications", "other.desktop")
	if err := os.MkdirAll(filepath.Dir(other), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if code := runAddLauncher(&out); code != 0 {
		t.Fatalf("code %d: %s", code, out.String())
	}
	entry, icon := launcherFiles()
	if !exists(icon) {
		t.Error("no icon")
	}
	if tool, err := exec.LookPath("desktop-file-validate"); err == nil {
		if said, err := exec.Command(tool, entry).CombinedOutput(); err != nil {
			t.Errorf("%v: %s", err, said)
		}
	}

	if r := uninstallWith(k, "n\n", nil, false); r.code != 0 || exists(entry) || exists(icon) || !exists(other) {
		t.Errorf("after uninstall (code %d): entry %v, icon %v, another app's %v", r.code, exists(entry), exists(icon), exists(other))
	}
}

func TestLauncherQuotesThePath(t *testing.T) {
	if got := desktopEntry(`/home/a b/100%/$x/nexusql`); !strings.Contains(got, `"/home/a b/100%%/\\$x/nexusql"`+"\n") {
		t.Error(got)
	}
}
