//go:build !windows

package main

import "log"

func main() { log.Fatal("the launcher is for Windows; run nexusql") }
