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
	// Fail, when set, is asked before each call, with "load", "save" or
	// "delete" and the key; the call returns its error, when it gives one.
	Fail func(op, key string) error
}

func (s *Storage) fail(op, key string) error {
	if s.Fail == nil {
		return nil
	}
	return s.Fail(op, key)
}

func NewStorage() *Storage { return &Storage{data: map[string][]byte{}} }

func (s *Storage) Load(key string) ([]byte, error) {
	if err := s.fail("load", key); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.data[key]
	if !ok {
		return nil, platform.ErrNotFound
	}
	return bytes.Clone(d), nil
}

func (s *Storage) Save(key string, data []byte) error {
	if err := s.fail("save", key); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = bytes.Clone(data)
	return nil
}

func (s *Storage) Delete(key string) error {
	if err := s.fail("delete", key); err != nil {
		return err
	}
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
