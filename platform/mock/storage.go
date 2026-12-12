// Package mock holds fakes of the platform interfaces for tests.
package mock

import (
	"bytes"
	"sync"

	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// Storage is an in-memory platform.Storage.
type Storage struct {
	mu   sync.Mutex
	data map[string][]byte
}

func NewStorage() *Storage { return &Storage{data: map[string][]byte{}} }

func (s *Storage) Load(key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.data[key]
	if !ok {
		return nil, platform.ErrNotFound
	}
	return bytes.Clone(d), nil
}

func (s *Storage) Save(key string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = bytes.Clone(data)
	return nil
}

func (s *Storage) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
	return nil
}

// SecureStorage is an in-memory platform.SecureStorage.
type SecureStorage struct{ Storage }

func NewSecureStorage() *SecureStorage {
	return &SecureStorage{Storage{data: map[string][]byte{}}}
}

var (
	_ platform.Storage       = (*Storage)(nil)
	_ platform.SecureStorage = (*SecureStorage)(nil)
)
