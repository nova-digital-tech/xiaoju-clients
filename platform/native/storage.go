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
func NewStorage() (*Storage, error) {
	data, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(data, "storage")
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

// SecureStorage is a platform.SecureStorage in the system's credential store.
type SecureStorage struct{}

func (SecureStorage) Load(key string) ([]byte, error) {
	data, err := mygo.Secrets.Get(key)
	if errors.Is(err, mygo.ErrSecretNotFound) {
		return nil, platform.ErrNotFound
	}
	return data, err
}

func (SecureStorage) Save(key string, data []byte) error { return mygo.Secrets.Set(key, data) }

func (SecureStorage) Delete(key string) error { return mygo.Secrets.Delete(key) }

var (
	_ platform.Storage       = (*Storage)(nil)
	_ platform.SecureStorage = SecureStorage{}
)
