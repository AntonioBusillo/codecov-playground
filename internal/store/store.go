// Package store is a tiny thread-safe in-memory key/value store.
package store

import (
	"errors"
	"sort"
	"sync"
)

// ErrEmptyKey is returned when a key is empty.
var ErrEmptyKey = errors.New("empty key")

// Store is a concurrency-safe map of strings.
type Store struct {
	mu sync.RWMutex
	m  map[string]string
}

// New returns an empty Store.
func New() *Store {
	return &Store{m: make(map[string]string)}
}

// Set stores value under key.
func (s *Store) Set(key, value string) error {
	if key == "" {
		return ErrEmptyKey
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
	return nil
}

// Get returns the value for key and whether it exists.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[key]
	return v, ok
}

// Delete removes key. Deleting an absent key is a no-op.
func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, key)
}

// Len returns the number of entries.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.m)
}

// Keys returns the keys in sorted order.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.m))
	for k := range s.m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
