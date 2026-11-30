package projects

import (
	"errors"

	"github.com/zalando/go-keyring"
)

// service names NexusQL's entries in Keychain Access, Credential Manager or Seahorse.
const service = "NexusQL"

type keychain struct{}

// Keychain is the OS keychain: macOS Keychain, Windows Credential Manager, or the Secret
// Service (GNOME Keyring, KWallet) on Linux.
func Keychain() Secrets { return keychain{} }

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
