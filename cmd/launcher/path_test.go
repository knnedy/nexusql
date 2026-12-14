package main

import "testing"

func TestPathKeepsEveryOtherEntry(t *testing.T) {
	const dir = `C:\Users\Ana\AppData\Local\Programs\NexusQL`
	for _, c := range []struct{ path, with, without string }{
		{"", dir, ""},
		{`%USERPROFILE%\bin`, `%USERPROFILE%\bin;` + dir, `%USERPROFILE%\bin`},
		{`C:\a;`, `C:\a;` + dir, `C:\a;`},
		{`C:\a;` + dir + `;C:\b`, `C:\a;` + dir + `;C:\b`, `C:\a;C:\b`},
		{`c:\users\ana\appdata\local\programs\nexusql\;C:\b`, `c:\users\ana\appdata\local\programs\nexusql\;C:\b`, `C:\b`},
		{dir + `2`, dir + `2;` + dir, dir + `2`},
	} {
		if got := withDir(c.path, dir); got != c.with {
			t.Errorf("withDir(%q) = %q, want %q", c.path, got, c.with)
		}
		if got := withoutDir(c.path, dir); got != c.without {
			t.Errorf("withoutDir(%q) = %q, want %q", c.path, got, c.without)
		}
	}
}
