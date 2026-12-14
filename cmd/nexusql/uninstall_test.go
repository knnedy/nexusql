package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knnedy/nexusql/internal/projects"
)

type keychain struct {
	m    map[string]string
	down bool
}

func (k *keychain) Get(id string) (string, error) {
	if v, ok := k.m[id]; ok {
		return v, nil
	}
	return "", projects.ErrNoSecret
}
func (k *keychain) Set(id, v string) error { k.m[id] = v; return nil }
func (k *keychain) Delete(id string) error {
	if k.down {
		return errors.New("keychain refused")
	}
	delete(k.m, id)
	return nil
}

// saved gives a throwaway home one project whose password is in k.
func saved(t *testing.T) (home string, k *keychain) {
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share")) // uninstall clears the menu entry
	k = &keychain{m: map[string]string{}}
	s, err := projects.NewStore(k)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create("shop", "postgres://u:pw@db/shop", "postgres"); err != nil {
		t.Fatal(err)
	}
	return home, k
}

type run struct {
	code    int
	out     string
	removed []string
}

func uninstallWith(k projects.Secrets, answer string, removeErr error, underSudo bool) run {
	var out bytes.Buffer
	var r run
	r.code = runUninstall(uninstaller{
		in:      strings.NewReader(answer),
		out:     &out,
		exe:     "/opt/bin/nexusql",
		secrets: k,
		removeExe: func(exe string) error {
			r.removed = append(r.removed, exe)
			return removeErr
		},
		underSudo: underSudo,
	})
	r.out = out.String()
	return r
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func TestUninstallWithYesRemovesTheProjectsTheirPasswordsAndTheBinary(t *testing.T) {
	home, k := saved(t)
	r := uninstallWith(k, "y\n", nil, false)
	if r.code != 0 || len(r.removed) != 1 {
		t.Fatalf("code %d, removed %v\n%s", r.code, r.removed, r.out)
	}
	if exists(filepath.Join(home, ".nexusql")) || len(k.m) != 0 {
		t.Fatalf("left: folder %v, keychain %v", exists(filepath.Join(home, ".nexusql")), k.m)
	}
}

func TestUninstallKeepsTheProjectsUnlessAskedToDeleteThem(t *testing.T) {
	for _, answer := range []string{"\n", "n\n", ""} {
		t.Run(fmt.Sprintf("%q", answer), func(t *testing.T) {
			home, k := saved(t)
			r := uninstallWith(k, answer, nil, false)
			if r.code != 0 || len(r.removed) != 1 {
				t.Fatalf("code %d, removed %v\n%s", r.code, r.removed, r.out)
			}
			if !exists(filepath.Join(home, ".nexusql", "projects.json")) || len(k.m) != 1 {
				t.Fatal("deleted the projects without a yes")
			}
		})
	}
}

func TestUninstallSaysHowToFinishWhenTheBinaryNeedsAdmin(t *testing.T) {
	_, k := saved(t)
	r := uninstallWith(k, "y\n", fs.ErrPermission, false)
	if r.code == 0 || !strings.Contains(r.out, "sudo rm /opt/bin/nexusql") {
		t.Fatalf("code %d\n%s", r.code, r.out)
	}
}

func TestUninstallUnderSudoTouchesNothing(t *testing.T) {
	home, k := saved(t)
	r := uninstallWith(k, "y\n", nil, true)
	if r.code == 0 || len(r.removed) != 0 || !exists(filepath.Join(home, ".nexusql")) {
		t.Fatalf("code %d, removed %v\n%s", r.code, r.removed, r.out)
	}
}

func TestUninstallKeepsTheBinaryWhenTheProjectsCannotBeDeleted(t *testing.T) {
	_, k := saved(t)
	k.down = true
	r := uninstallWith(k, "y\n", nil, false)
	if r.code == 0 || len(r.removed) != 0 {
		t.Fatalf("code %d, removed %v\n%s", r.code, r.removed, r.out)
	}
}
