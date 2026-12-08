package store

import (
	"encoding/json"
	"os"
	"time"
)

type snapshotEntry struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Save writes every entry to path as JSON so the store survives restarts.
func (s *Store) Save(path string) error {
	s.mu.RLock()
	var out []snapshotEntry
	for k, e := range s.data {
		out = append(out, snapshotEntry{Key: k, Value: e.value, ExpiresAt: e.expiresAt})
	}
	s.mu.RUnlock()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(out)
}

// Load replaces the store contents with the snapshot at path.
func (s *Store) Load(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var in []snapshotEntry
	if err := json.Unmarshal(b, &in); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]entry)
	for _, e := range in {
		s.data[e.Key] = entry{value: e.Value, expiresAt: e.ExpiresAt}
	}
	return nil
}

// Sweep removes expired entries and returns how many were dropped.
func (s *Store) Sweep() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for k, e := range s.data {
		if !e.expiresAt.IsZero() && s.now().After(e.expiresAt) {
			delete(s.data, k)
			n++
		}
	}
	return n
}
