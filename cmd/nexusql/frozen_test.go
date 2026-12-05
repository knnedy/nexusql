package main

import (
	"flag"
	"maps"
	"strings"
	"testing"
)

// The command line is frozen for 1.x (docs/v1-checklist.md): renaming, removing or changing the
// default of a flag or command breaks scripts, so it needs a deprecation first, not just an edit.
func TestTheCommandLineIsFrozen(t *testing.T) {
	fs := flag.NewFlagSet("nexusql", flag.ContinueOnError)
	defineFlags(fs)
	got := map[string]string{}
	fs.VisitAll(func(f *flag.Flag) { got[f.Name] = f.DefValue })
	want := map[string]string{
		"host": "", "port": "", "expose": "false", "tls-cert": "", "tls-key": "", "sqlite-dir": "",
		"query-timeout": "30s", "keychain": "true", "browser": "true", "version": "false",
	}
	if !maps.Equal(got, want) {
		t.Errorf("flags = %v\nfrozen = %v", got, want)
	}
	var b strings.Builder
	fs.SetOutput(&b)
	usage(fs)
	for _, form := range []string{"nexusql [flags]", "nexusql ./app.db", "nexusql update", "nexusql uninstall"} {
		if !strings.Contains(b.String(), form) {
			t.Errorf("usage lacks %q:\n%s", form, b.String())
		}
	}
}
