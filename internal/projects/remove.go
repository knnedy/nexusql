package projects

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// RemoveAll deletes ~/.nexusql (saved projects and the sample) after each project's
// keychain entry. If the keychain refuses, the folder stays: it holds the IDs that find them.
func RemoveAll(secrets Secrets) error {
	dir, err := nexusqlDir()
	if err != nil {
		return err
	}
	s := &store{projects: make(map[string]*Project), path: filepath.Join(dir, "projects.json"), cache: map[string]string{}}
	if err := s.load(); err != nil {
		return fmt.Errorf("read saved projects: %w", err)
	}
	for id, p := range s.projects {
		if p.Secret != string(InKeychain) {
			continue
		}
		if secrets == nil {
			return errors.New("passwords are in the keychain, but no keychain is open")
		}
		if err := secrets.Delete(id); err != nil && !errors.Is(err, ErrNoSecret) {
			return fmt.Errorf("delete the password of %q from the keychain: %w", p.Name, err)
		}
	}
	return os.RemoveAll(dir)
}
