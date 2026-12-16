// Package lifecycle lets the app's own page update, restart and quit the running NexusQL.
package lifecycle

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/knnedy/nexusql/internal/selfupdate"
)

const (
	checkEvery = 24 * time.Hour
	retryAfter = time.Hour        // after a check that failed, as offline
	checkLimit = 30 * time.Second // in the background, so a slow connection still gets its answer
)

var (
	// ErrStopping means NexusQL is already on its way down.
	ErrStopping = errors.New("NexusQL is already stopping")
	// ErrUpdating means another page started the update.
	ErrUpdating = errors.New("NexusQL is already updating")
)

// Options configure a Manager; Exe is the binary's path as it was at start.
type Options struct {
	Version string
	Exe     string
	File    string // keeps the last check and the switch; "" keeps them for this run
	Updater selfupdate.Updater
	Now     func() time.Time
}

// Progress is how much of the update has arrived; Total is 0 while unknown.
type Progress struct {
	Done  int64 `json:"done"`
	Total int64 `json:"total"`
}

// Status is what the page shows; Command replaces the button where CanInstall is false.
type Status struct {
	Version    string     `json:"version"`
	Latest     string     `json:"latest,omitempty"`
	Update     bool       `json:"update"`
	CanInstall bool       `json:"canInstall"`
	Command    string     `json:"command,omitempty"`
	Check      bool       `json:"check"`
	CheckedAt  *time.Time `json:"checkedAt,omitempty"`
	Progress   *Progress  `json:"progress,omitempty"`
	// Checking means GitHub is being asked; the answer comes in a later Status.
	Checking bool `json:"checking,omitempty"`
}

type saved struct {
	Off       bool       `json:"off,omitempty"`
	Latest    string     `json:"latest,omitempty"`
	CheckedAt *time.Time `json:"checkedAt,omitempty"`
}

// Manager knows the running version and the latest, and stops the server when told to.
type Manager struct {
	o    Options
	done chan struct{}

	mu       sync.Mutex
	checking bool
	saved    saved
	tried    time.Time
	progress *Progress
	stopping bool
	restart  bool
}

// New reads what the last run saved; a missing or broken file starts afresh.
func New(o Options) *Manager {
	if o.Now == nil {
		o.Now = time.Now
	}
	m := &Manager{o: o, done: make(chan struct{})}
	if data, err := os.ReadFile(o.File); err == nil {
		_ = json.Unmarshal(data, &m.saved)
	}
	return m
}

// Done closes when the server should stop; Restarting then says whether to start again.
func (m *Manager) Done() <-chan struct{} { return m.done }

// Restarting reports whether the stop is for an update.
func (m *Manager) Restarting() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.restart
}

// Quit stops the server.
func (m *Manager) Quit() { m.stop(false) }

func (m *Manager) stop(restart bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopping {
		return
	}
	m.stopping, m.restart = true, restart
	close(m.done)
}

// Status reports the versions at once; a check due, a day after the last, runs meanwhile.
func (m *Manager) Status(context.Context) Status {
	m.mu.Lock()
	if m.due() {
		m.checking, m.tried = true, m.o.Now()
		go m.check()
	}
	s := Status{Version: m.o.Version, Latest: m.saved.Latest, Check: !m.saved.Off, CheckedAt: m.saved.CheckedAt, Checking: m.checking}
	if m.progress != nil {
		p := *m.progress
		s.Progress = &p
	}
	m.mu.Unlock()
	s.Update = s.Check && selfupdate.Newer(s.Latest, s.Version)
	if s.Update {
		if s.CanInstall = writable(filepath.Dir(m.o.Exe)); !s.CanInstall {
			s.Command = command()
		}
	}
	return s
}

// due reports whether to ask GitHub now; callers hold mu.
func (m *Manager) due() bool {
	now := m.o.Now()
	return !m.checking && !m.saved.Off && !m.stopping && m.progress == nil && selfupdate.Released(m.o.Version) &&
		(m.saved.CheckedAt == nil || now.Sub(*m.saved.CheckedAt) >= checkEvery) &&
		(m.tried.IsZero() || now.Sub(m.tried) >= retryAfter)
}

func (m *Manager) check() {
	ctx, cancel := context.WithTimeout(context.Background(), checkLimit)
	defer cancel()
	latest, err := m.o.Updater.Latest(ctx)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checking = false
	if err != nil {
		return // offline is not news
	}
	now := m.o.Now()
	m.saved.Latest, m.saved.CheckedAt = latest, &now
	_ = m.save()
}

// SetCheck turns the daily check on or off, for this run and the next ones.
func (m *Manager) SetCheck(on bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saved.Off = !on
	return m.save()
}

// Update installs the latest release and, once it is in place, restarts into it.
func (m *Manager) Update(ctx context.Context) error {
	m.mu.Lock()
	switch {
	case m.stopping:
		m.mu.Unlock()
		return ErrStopping
	case m.progress != nil:
		m.mu.Unlock()
		return ErrUpdating
	}
	m.progress = &Progress{}
	m.mu.Unlock()

	u := m.o.Updater
	u.Progress = func(done, total int64) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.progress = &Progress{Done: done, Total: total}
	}
	res, err := u.Update(ctx, m.o.Version, m.o.Exe)
	if err == nil && !res.Updated {
		err = errors.New("NexusQL " + m.o.Version + " is already the latest version")
	}
	if err != nil {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.progress = nil
		return err
	}
	m.stop(true)
	return nil
}

// save writes the file; callers hold mu.
func (m *Manager) save() error {
	if m.o.File == "" {
		return nil
	}
	data, err := json.Marshal(m.saved)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.o.File), 0o700); err != nil {
		return err
	}
	return os.WriteFile(m.o.File, data, 0o600)
}

func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".nexusql-write-*")
	if err != nil {
		return false
	}
	f.Close()
	_ = os.Remove(f.Name())
	return true
}

func command() string {
	if runtime.GOOS == "windows" {
		return "nexusql update" // from a terminal opened as administrator
	}
	return "sudo nexusql update"
}
