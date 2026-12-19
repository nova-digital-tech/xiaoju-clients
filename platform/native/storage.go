// Package native holds the real implementations of the platform interfaces:
// files, MyGo's secure storage, the system clock, the WebSocket, log-in and
// app information.
package native

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Storage is a platform.Storage with one file per key.
type Storage struct{ dir string }

// NewStorage keeps the files in "storage" under the app's data directory.
func NewStorage() (*Storage, error) { return newStorage("storage") }

// newStorage keeps the files in name under the app's data directory. The
// directory and the files are the user's alone (0700, and os.CreateTemp's 0600).
func newStorage(name string) (*Storage, error) {
	data, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(data, name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Storage{dir}, nil
}

// path escapes the key: keys hold slashes ("records/<account>"), and no key
// may name a file outside dir.
func (s *Storage) path(key string) string {
	return filepath.Join(s.dir, url.QueryEscape(key)+".dat")
}

func (s *Storage) Load(key string) ([]byte, error) {
	data, err := os.ReadFile(s.path(key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, platform.ErrNotFound
	}
	return data, err
}

// Save writes a temporary file and renames it, so that a crash leaves the old
// content or the new, never a part.
func (s *Storage) Save(key string, data []byte) error {
	f, err := os.CreateTemp(s.dir, "*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // fails once renamed
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), s.path(key))
}

func (s *Storage) Delete(key string) error {
	if err := os.Remove(s.path(key)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// secrets is the part of mygo.Secrets that SecureStorage uses.
type secrets interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte) error
	Delete(key string) error
}

// SecureStorage is a platform.SecureStorage in the system's credential store.
// Where the system has none (Linux without a Secret Service: the store fails
// with errors.ErrUnsupported), it keeps the secrets in plain files in
// "secrets" under the app's data directory, readable by the user only.
type SecureStorage struct {
	store secrets // mygo.Secrets; tests replace it
}

// NewSecureStorage uses the system's credential store.
func NewSecureStorage() *SecureStorage { return &SecureStorage{store: mygo.Secrets} }

// unsupported says the system has no credential store.
func unsupported(err error) bool { return errors.Is(err, errors.ErrUnsupported) }

// files is the fallback where the system has no credential store.
func files() (*Storage, error) { return newStorage("secrets") }

func (s *SecureStorage) Load(key string) ([]byte, error) {
	data, err := s.store.Get(key)
	if unsupported(err) {
		f, err := files()
		if err != nil {
			return nil, err
		}
		return f.Load(key)
	}
	if errors.Is(err, mygo.ErrSecretNotFound) {
		return nil, platform.ErrNotFound
	}
	return data, err
}

func (s *SecureStorage) Save(key string, data []byte) error {
	err := s.store.Set(key, data)
	if unsupported(err) {
		f, err := files()
		if err != nil {
			return err
		}
		return f.Save(key, data)
	}
	return err
}

func (s *SecureStorage) Delete(key string) error {
	err := s.store.Delete(key)
	if unsupported(err) {
		f, err := files()
		if err != nil {
			return err
		}
		return f.Delete(key)
	}
	return err
}

var (
	_ platform.Storage       = (*Storage)(nil)
	_ platform.SecureStorage = (*SecureStorage)(nil)
)
