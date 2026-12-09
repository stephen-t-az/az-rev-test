// Package store is a small in-memory key/value store with per-key TTLs.
package store

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrNotFound is returned when a key is missing or expired.
var ErrNotFound = errors.New("store: key not found")

type entry struct {
	value     string
	expiresAt time.Time
}

// Store is safe for concurrent use.
type Store struct {
	mu   sync.RWMutex
	data map[string]entry
	now  func() time.Time
}

// New returns an empty store.
func New() *Store {
	return &Store{data: map[string]entry{}, now: time.Now}
}

// Set stores value under key. A ttl of zero or negative means the key never expires.
func (s *Store) Set(key, value string, ttl time.Duration) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}
	if len(key) > 256 {
		return errors.New("key too long")
	}
	if len(value) > 1024*1024 {
		return errors.New("value too large")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e := entry{value: value}
	if ttl > 0 {
		e.expiresAt = s.now().Add(ttl)
	}
	s.data[key] = e
	return nil
}

// Get returns the value for key, deleting it if it has expired.
func (s *Store) Get(key string) (string, error) {
	s.mu.RLock()
	e, ok := s.data[key]
	s.mu.RUnlock()
	if !ok {
		return "", ErrNotFound
	}
	if !e.expiresAt.IsZero() && s.now().After(e.expiresAt) {
		s.mu.Lock()
		// Re-check after acquiring write lock to avoid race
		e2, ok2 := s.data[key]
		if ok2 && e2.expiresAt == e.expiresAt {
			delete(s.data, key)
		}
		s.mu.Unlock()
		return "", ErrNotFound
	}
	return e.value, nil
}

// Delete removes key. It reports whether the key existed.
func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[key]
	if ok {
		delete(s.data, key)
	}
	return ok
}

// Keys returns all live keys.

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrNotFound is returned when a key is missing or expired.
var ErrNotFound = errors.New("store: key not found")

type entry struct {
	value     string
	expiresAt time.Time
}

// Store is safe for concurrent use.
type Store struct {
	mu   sync.RWMutex
	data map[string]entry
	now  func() time.Time
}

// New returns an empty store.
func New() *Store {
	return &Store{data: map[string]entry{}, now: time.Now}
}

// Set stores value under key. A ttl of zero or negative means the key never expires.
func (s *Store) Set(key, value string, ttl time.Duration) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}
	if len(key) > 256 {
		return errors.New("key too long")
	}
	if len(value) > 1024*1024 {
		return errors.New("value too large")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e := entry{value: value}
	if ttl > 0 {
		e.expiresAt = s.now().Add(ttl)
	}
	s.data[key] = e
	return nil
}

// Get returns the value for key, deleting it if it has expired.
func (s *Store) Get(key string) (string, error) {
	s.mu.RLock()
	e, ok := s.data[key]
	s.mu.RUnlock()
	if !ok {
		return "", ErrNotFound
	}
	if !e.expiresAt.IsZero() && s.now().After(e.expiresAt) {
		s.mu.Lock()
		// Re-check after acquiring write lock to avoid race
		e2, ok2 := s.data[key]
		if ok2 && e2.expiresAt == e.expiresAt {
			delete(s.data, key)
		}
		s.mu.Unlock()
		return "", ErrNotFound
	}
	return e.value, nil
}

// Delete removes key. It reports whether the key existed.
func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.data[key]
	if ok {
		delete(s.data, key)
	}
	return ok
}

// Keys returns all live keys.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for k, e := range s.data {
		if e.expiresAt.IsZero() || s.now().Before(e.expiresAt) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for k, e := range s.data {
		if e.expiresAt.IsZero() || s.now().Before(e.expiresAt) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}
