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
// "secrets" under the app's data directory, readable by the user only, and a
// deletion the store could not take as a marker file. A working store needs
// no files: the directory is made only for the fallback.
//
// The store can come and go between runs. A file is always newer than the
// store's copy, as every write to the store removes it: Load moves a secret
// or a deletion into the store once there is one, and Save and Delete to the
// store leave no file behind.
type SecureStorage struct {
	store secrets // mygo.Secrets; tests replace it
}

// deleted ends the key of the marker of a deletion the store could not take.
const deleted = "\x00deleted"

// NewSecureStorage uses the system's credential store.
func NewSecureStorage() *SecureStorage { return newSecureStorage(mygo.Secrets) }

func newSecureStorage(store secrets) *SecureStorage { return &SecureStorage{store} }

// unsupported says the system has no credential store.
func unsupported(err error) bool { return errors.Is(err, errors.ErrUnsupported) }

// files returns the fallback files, making their directory.
func files() (*Storage, error) { return newStorage("secrets") }

// existing returns the fallback files when their directory exists, else nil.
func existing() *Storage {
	data, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil
	}
	dir := filepath.Join(data, "secrets")
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil
	}
	return &Storage{dir}
}

func (s *SecureStorage) Load(key string) ([]byte, error) {
	if f := existing(); f != nil {
		if _, err := f.Load(key + deleted); err == nil {
			if s.store.Delete(key) == nil {
				_ = f.Delete(key + deleted) // taken; a marker left behind is taken again
			}
			return nil, platform.ErrNotFound
		}
		if data, err := f.Load(key); err == nil {
			if s.store.Set(key, data) == nil {
				_ = f.Delete(key) // moved; a file left behind is moved again
			}
			return data, nil
		}
	}
	data, err := s.store.Get(key)
	if unsupported(err) || errors.Is(err, mygo.ErrSecretNotFound) {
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
		if err := f.Delete(key + deleted); err != nil {
			return err
		}
		return f.Save(key, data)
	}
	if err != nil {
		return err
	}
	return clearFiles(key)
}

func (s *SecureStorage) Delete(key string) error {
	err := s.store.Delete(key)
	if unsupported(err) {
		f, err := files()
		if err != nil {
			return err
		}
		if err := f.Delete(key); err != nil {
			return err
		}
		return f.Save(key+deleted, nil)
	}
	if err != nil {
		return err
	}
	return clearFiles(key)
}

// clearFiles removes the files of key after the store took a write.
func clearFiles(key string) error {
	f := existing()
	if f == nil {
		return nil
	}
	return errors.Join(f.Delete(key), f.Delete(key+deleted))
}

var (
	_ platform.Storage       = (*Storage)(nil)
	_ platform.SecureStorage = (*SecureStorage)(nil)
)
