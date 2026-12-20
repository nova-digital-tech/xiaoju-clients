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
	return rename(f.Name(), s.path(key))
}

// rename commits a save; tests make it fail.
var rename = os.Rename

func (s *Storage) Delete(key string) error {
	if err := os.Remove(s.path(key)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// secrets is the part of mygo.Secrets that SecureStorage uses.
type secrets interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte, opts ...mygo.SecretOptions) error
	Delete(key string) error
}

// SecureStorage is a platform.SecureStorage in the system's credential store.
// Where the system has none (Linux without a Secret Service: the store fails
// with errors.ErrUnsupported), it keeps the secrets in plain files in
// "secrets" under the app's data directory, readable by the user only. A
// working store needs no files: the directory is made only for the fallback.
//
// The file of a key holds one of two states, a secret or a deletion the
// store could not take, so that one atomic save replaces either with the
// other. The store can come and go between runs, and a file is always newer
// than the store's copy: Load passes its state on to the store once there is
// one, and a write while a file exists puts the new state in the file first,
// so that a failure part way leaves the new state, never the old.
type SecureStorage struct {
	store secrets // mygo.Secrets; tests replace it
}

// The first byte of a fallback file.
const (
	stateSecret  byte = 's' // followed by the secret
	stateDeleted byte = 'd'
)

// NewSecureStorage uses the system's credential store.
func NewSecureStorage() *SecureStorage { return newSecureStorage(mygo.Secrets) }

func newSecureStorage(store secrets) *SecureStorage { return &SecureStorage{store} }

// unsupported says the system has no credential store.
func unsupported(err error) bool { return errors.Is(err, errors.ErrUnsupported) }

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
		if state, err := f.Load(key); err == nil && len(state) > 0 {
			switch state[0] {
			case stateDeleted:
				if s.store.Delete(key) == nil {
					_ = f.Delete(key) // passed on; a file left behind is passed on again
				}
				return nil, platform.ErrNotFound
			case stateSecret:
				data := state[1:]
				if s.store.Set(key, data) == nil {
					_ = f.Delete(key)
				}
				return data, nil
			}
		}
	}
	data, err := s.store.Get(key)
	if unsupported(err) || errors.Is(err, mygo.ErrSecretNotFound) {
		return nil, platform.ErrNotFound
	}
	return data, err
}

func (s *SecureStorage) Save(key string, data []byte) error {
	return s.write(key, append([]byte{stateSecret}, data...), func() error { return s.store.Set(key, data) })
}

func (s *SecureStorage) Delete(key string) error {
	return s.write(key, []byte{stateDeleted}, func() error { return s.store.Delete(key) })
}

// write gives key the state, by op on the store or, without one, in its file.
func (s *SecureStorage) write(key string, state []byte, op func() error) error {
	f := existing()
	pending := false
	if f != nil {
		_, err := f.Load(key)
		pending = err == nil
	}
	if pending {
		if err := f.Save(key, state); err != nil {
			return err
		}
	}
	err := op()
	if unsupported(err) {
		if pending {
			return nil
		}
		f, err := newStorage("secrets")
		if err != nil {
			return err
		}
		return f.Save(key, state)
	}
	if err != nil || !pending {
		return err
	}
	return f.Delete(key)
}

var (
	_ platform.Storage       = (*Storage)(nil)
	_ platform.SecureStorage = (*SecureStorage)(nil)
)
