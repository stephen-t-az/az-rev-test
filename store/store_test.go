// store/store_test.go
package store

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestSetRejectsInvalidKeysAndValues(t *testing.T) {
	s := New()

	// Empty key
	if err := s.Set("", "val", 0); err == nil {
		t.Error("expected error for empty key")
	}

	// Key too long
	longKey := make([]byte, 257)
	for i := range longKey {
		longKey[i] = 'a'
	}
	if err := s.Set(string(longKey), "val", 0); err == nil {
		t.Error("expected error for key too long")
	}

	// Value too large
	largeVal := make([]byte, 1024*1024+1)
	for i := range largeVal {
		largeVal[i] = 'b'
	}
	if err := s.Set("key", string(largeVal), 0); err == nil {
		t.Error("expected error for value too large")
	}
}

func TestGetReturnsErrNotFoundForMissingOrExpired(t *testing.T) {
	s := New()

	// Missing key
	_, err := s.Get("missing")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound for missing key, got %v", err)
	}

	// Expired key
	s.now = func() time.Time { return time.Unix(1000, 0) }
	s.Set("key", "value", time.Second)
	s.now = func() time.Time { return time.Unix(2000, 0) } // after expiry

	_, err = s.Get("key")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound for expired key, got %v", err)
	}
}

func TestDeleteReturnsCorrectStatus(t *testing.T) {
	s := New()

	s.Set("key", "value", 0)
	if !s.Delete("key") {
		t.Error("expected Delete to return true for existing key")
	}
	if s.Delete("key") {
		t.Error("expected Delete to return false for missing key")
	}
}

func TestKeysReturnsSortedUnexpiredKeys(t *testing.T) {
	s := New()

	s.Set("b", "2", 0)
	s.Set("a", "1", 0)
	s.Set("c", "3", time.Second)
	// expire c
	s.now = func() time.Time { return time.Now().Add(2 * time.Second) }

	keys := s.Keys()
	if len(keys) != 2 {
		t.Errorf("expected 2 keys, got %d", len(keys))
	}
	if keys[0] != "a" || keys[1] != "b" {
		t.Errorf("expected keys sorted [a b], got %v", keys)
	}
}

func TestConcurrencySafety(t *testing.T) {
	s := New()

	var wg sync.WaitGroup
	n := 100

	// Concurrent sets
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := "key" + strconv.Itoa(i)
			s.Set(key, "val", 0)
		}(i)
	}

	wg.Wait()

	// Concurrent gets and deletes
	for i := 0; i < n; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			key := "key" + strconv.Itoa(i)
			s.Get(key)
		}(i)
		go func(i int) {
			defer wg.Done()
			key := "key" + strconv.Itoa(i)
			s.Delete(key)
		}(i)
	}
	wg.Wait()
}