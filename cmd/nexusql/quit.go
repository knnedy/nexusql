package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"

	"github.com/knnedy/nexusql/internal/config"
	"github.com/knnedy/nexusql/internal/server"
)

// runQuit stops the NexusQL this account has running and waits until it is gone.
func runQuit(ctx context.Context, out io.Writer, args []string) int {
	fs := flag.NewFlagSet("quit", flag.ContinueOnError)
	fs.SetOutput(out)
	port := fs.String("port", "", "TCP port it runs on (default 7080)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	// Loading the settings makes a token where there is none; without one, nothing runs here.
	if !fileExists(filepath.Join(stateDir(), "token")) {
		fmt.Fprintln(out, "NexusQL is not running")
		return 0
	}
	cfg, err := config.Load(config.Flags{Port: *port, StateDir: stateDir()})
	if err != nil {
		fmt.Fprintln(out, "nexusql:", err)
		return 1
	}
	// The token goes only to a server that has proved it holds it.
	if !server.Running(ctx, cfg.Addr(), cfg.Token) {
		fmt.Fprintln(out, "NexusQL is not running at", cfg.URL("/"))
		return 0
	}
	if err := askToQuit(ctx, cfg); err != nil {
		fmt.Fprintln(out, "Could not stop NexusQL:", err)
		return 1
	}
	for range 100 {
		if !server.Running(ctx, cfg.Addr(), cfg.Token) {
			fmt.Fprintln(out, "NexusQL stopped")
			return 0
		}
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Fprintln(out, "NexusQL is still stopping; a query may be running")
	return 1
}

func askToQuit(ctx context.Context, cfg config.Config) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+cfg.Addr()+"/api/app/quit", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}} // no proxy: this machine
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("it answered %s", res.Status)
	}
	return nil
}
