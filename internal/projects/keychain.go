package projects

import (
	"errors"
	"time"

	"github.com/zalando/go-keyring"
)

// service names NexusQL's entries in Keychain Access, Credential Manager or Seahorse.
const service = "NexusQL"

type keychain struct{}

// keychainTimeout bounds each keychain call: a locked keychain waits on an unlock prompt,
// and a save must not wait with it. Past it, this run keeps passwords in the file.
const keychainTimeout = 10 * time.Second

var errKeychainTimeout = errors.New("the keychain did not answer in time")

// Keychain is the OS keychain: macOS Keychain, Windows Credential Manager, or the Secret
// Service (GNOME Keyring, KWallet) on Linux.
func Keychain() Secrets { return withTimeout(keychain{}, keychainTimeout) }

type timed struct {
	s Secrets
	d time.Duration
}

// withTimeout gives up on a call to s after d; the call itself runs on and is ignored.
func withTimeout(s Secrets, d time.Duration) Secrets { return timed{s, d} }

func (t timed) Get(id string) (string, error) {
	type answer struct {
		v   string
		err error
	}
	c := make(chan answer, 1)
	go func() { v, err := t.s.Get(id); c <- answer{v, err} }()
	select {
	case a := <-c:
		return a.v, a.err
	case <-time.After(t.d):
		return "", errKeychainTimeout
	}
}

func (t timed) Set(id, uri string) error { return t.wait(func() error { return t.s.Set(id, uri) }) }

func (t timed) Delete(id string) error { return t.wait(func() error { return t.s.Delete(id) }) }

func (t timed) wait(call func() error) error {
	c := make(chan error, 1)
	go func() { c <- call() }()
	select {
	case err := <-c:
		return err
	case <-time.After(t.d):
		return errKeychainTimeout
	}
}

func (keychain) Get(id string) (string, error) {
	v, err := keyring.Get(service, id)
	return v, notFound(err)
}

func (keychain) Set(id, uri string) error { return keyring.Set(service, id, uri) }

func (keychain) Delete(id string) error { return notFound(keyring.Delete(service, id)) }

func notFound(err error) error {
	if errors.Is(err, keyring.ErrNotFound) {
		return ErrNoSecret
	}
	return err
}
