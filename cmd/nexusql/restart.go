package main

import "os"

// restarted marks a process started by an update: its page is already open in the browser.
const restarted = "NEXUSQL_RESTARTED"

// wasRestarted reads the mark and clears it, so nothing this process starts inherits it.
func wasRestarted() bool {
	was := os.Getenv(restarted) != ""
	_ = os.Unsetenv(restarted)
	return was
}
