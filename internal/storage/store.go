package storage

import (
	"bytes"
	"errors"
	"sync"
)

// ErrNotFound is returned when a key is not in the store.
var ErrNotFound = errors.New("key not found")

// MemoryStore is an in-memory key/value store. It is safe for concurrent use.
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string][]byte
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string][]byte),
	}
}

// Set stores a copy of value under key and replaces any earlier value.
// The caller may modify value after Set returns.
func (s *MemoryStore) Set(key string, value []byte) {
	copiedValue := bytes.Clone(value)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = copiedValue
}

// Get returns a copy of the value stored under key.
// It returns ErrNotFound if the key does not exist.
func (s *MemoryStore) Get(key string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, ok := s.data[key]

	if !ok {
		return nil, ErrNotFound
	}

	copiedValue := bytes.Clone(value)

	return copiedValue, nil
}

// Delete removes key from the store. It reports whether the key existed.
func (s *MemoryStore) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.data[key]
	if ok {
		delete(s.data, key)
	}

	return ok
}
