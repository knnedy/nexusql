// Command launcher starts NexusQL on Windows without a console window; the Start menu icon
// opens it. The installer also has it edit PATH and delete saved projects.
package main

import "strings"

// withDir adds dir to the end of a PATH value, unless it is there already.
func withDir(path, dir string) string {
	for entry := range strings.SplitSeq(path, ";") {
		if sameDir(entry, dir) {
			return path
		}
	}
	if path == "" || strings.HasSuffix(path, ";") {
		return path + dir
	}
	return path + ";" + dir
}

// withoutDir takes dir out of a PATH value and leaves every other entry as it was.
func withoutDir(path, dir string) string {
	var kept []string
	for entry := range strings.SplitSeq(path, ";") {
		if !sameDir(entry, dir) {
			kept = append(kept, entry)
		}
	}
	return strings.Join(kept, ";")
}

func sameDir(a, b string) bool {
	clean := func(s string) string { return strings.TrimRight(strings.Trim(strings.TrimSpace(s), `"`), `\`) }
	return strings.EqualFold(clean(a), clean(b))
}
