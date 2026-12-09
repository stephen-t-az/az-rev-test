// api/handler_test.go
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"az-rev-test/metrics"
	"az-rev-test/ratelimit"
	"az-rev-test/store"
)

// mockStore implements minimal Store interface for testing Handler.
type mockStore struct {
	data     map[string]string
	ttl      map[string]time.Time
	statsVal map[string]int64
	mu       sync.Mutex
}

func newMockStore() *mockStore {
	return &mockStore{
		data:     make(map[string]string),
		ttl:      make(map[string]time.Time),
		statsVal: make(map[string]int64),
	}
}

func (m *mockStore) Get(key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	expiry, ok := m.ttl[key]
	if !ok {
		return "", store.ErrNotFound
	}
	if !expiry.IsZero() && time.Now().After(expiry) {
		delete(m.data, key)
		delete(m.ttl, key)
		return "", store.ErrNotFound
	}
	val, ok := m.data[key]
	if !ok {
		return "", store.ErrNotFound
	}
	return val, nil
}

func (m *mockStore) Set(key, value string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
	if ttl > 0 {
		m.ttl[key] = time.Now().Add(ttl)
	} else {
		m.ttl[key] = time.Time{}
	}
	return nil
}

func (m *mockStore) Delete(key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.data[key]; ok {
		delete(m.data, key)
		delete(m.ttl, key)
		return true
	}
	return false
}

func (m *mockStore) Keys() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	keys := make([]string, 0)
	now := time.Now()
	for k, v := range m.ttl {
		if !v.IsZero() && now.After(v) {
			continue
		}
		keys = append(keys, k)
	}
	// Sort keys to simulate behavior
	// Using simple bubble sort for brevity in test
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}

func (m *mockStore) Stats() map[string]int64 {
	return map[string]int64{"mock_stats": 42}
}

// mockLimiter implements Limiter interface for testing.
type mockLimiter struct {
	allow bool
	mu    sync.Mutex
	call  int
	limit int
}

func (l *mockLimiter) Allow(client string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.call++
	if l.limit > 0 && l.call > l.limit {
		return false
	}
	return l.allow
}

func (l *mockLimiter) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.call = 0
}

// mockMetricsRegistry mocks metrics.Registry for testing Observe calls.
type mockMetricsRegistry struct {
	mu       sync.Mutex
	observed []string
}

func (m *mockMetricsRegistry) Observe(route string, status int, latency time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.observed = append(m.observed, route+"-"+strconv.Itoa(status))
}

func setupHandler(limiterAllow bool, limiterLimit int) (*Handler, *mockStore, *mockLimiter, *mockMetricsRegistry) {
	store := newMockStore()
	limiter := &mockLimiter{allow: limiterAllow, limit: limiterLimit}
	metrics := &mockMetricsRegistry{}
	handler := &Handler{
		Store:   (*store)(store),
		Limiter: limiter,
		Metrics: metrics,
	}
	return handler, store, limiter, metrics
}

func TestGetKVKey(t *testing.T) {
	handler, store, _, _ := setupHandler(true, 0)
	store.Set("foo", "bar", 0)

	req := httptest.NewRequest(http.MethodGet, "/kv/foo", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK got %d", res.StatusCode)
	}

	var resp map[string]string
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response error: %v", err)
	}

	if resp["key"] != "foo" || resp["value"] != "bar" {
		t.Errorf("unexpected response body: %v", resp)
	}
}

func TestGetKVKeyInvalidKey(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	req := httptest.NewRequest(http.MethodGet, "/kv/invalid/key", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request got %d", res.StatusCode)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "invalid or empty key") {
		t.Errorf("unexpected error message: %s", body)
	}
}

func TestGetKVKeyMissing(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	req := httptest.NewRequest(http.MethodGet, "/kv/missing", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found got %d", res.StatusCode)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "not found") {
		t.Errorf("unexpected error message: %s", body)
	}
}

func TestPutKVKeyValid(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	payload := `{"value":"somevalue","ttl_seconds":10}`
	req := httptest.NewRequest(http.MethodPut, "/kv/mykey", strings.NewReader(payload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 No Content got %d", res.StatusCode)
	}
}

func TestPutKVKeyInvalidJSON(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	payload := `{"value":1234}` // value should be string
	req := httptest.NewRequest(http.MethodPut, "/kv/mykey", strings.NewReader(payload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request got %d", res.StatusCode)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "invalid JSON") {
		t.Errorf("unexpected error message: %s", body)
	}
}

func TestPutKVKeyMissingValueField(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	payload := `{"ttl_seconds":10}`
	req := httptest.NewRequest(http.MethodPut, "/kv/mykey", strings.NewReader(payload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request got %d", res.StatusCode)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "value field is required") {
		t.Errorf("unexpected error message: %s", body)
	}
}

func TestPutKVKeyInvalidTTL(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	payload := `{"value":"val","ttl_seconds":-1}`
	req := httptest.NewRequest(http.MethodPut, "/kv/mykey", strings.NewReader(payload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request got %d", res.StatusCode)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "ttl_seconds must be non-negative") {
		t.Errorf("unexpected error message: %s", body)
	}
}

func TestPutKVKeyLargePayload(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	// Create payload > 1MB
	largeValue := strings.Repeat("a", 1<<20+1)
	payload := `{"value":"` + largeValue + `","ttl_seconds":10}`
	req := httptest.NewRequest(http.MethodPut, "/kv/mykey", strings.NewReader(payload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for large payload got %d", res.StatusCode)
	}
}

func TestDeleteKVKeyExisting(t *testing.T) {
	handler, store, _, _ := setupHandler(true, 0)
	store.Set("todelete", "value", 0)

	req := httptest.NewRequest(http.MethodDelete, "/kv/todelete", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 No Content got %d", res.StatusCode)
	}
}

func TestDeleteKVKeyMissing(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	req := httptest.NewRequest(http.MethodDelete, "/kv/missing", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found got %d", res.StatusCode)
	}
}

func TestGetKVKeys(t *testing.T) {
	handler, store, _, _ := setupHandler(true, 0)
	store.Set("a", "1", 0)
	store.Set("b", "2", 0)

	req := httptest.NewRequest(http.MethodGet, "/kv", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK got %d", res.StatusCode)
	}

	var keys []string
	if err := json.NewDecoder(res.Body).Decode(&keys); err != nil {
		t.Fatalf("decode response error: %v", err)
	}

	if len(keys) != 2 || keys[0] != "a" || keys[1] != "b" {
		t.Errorf("unexpected keys: %v", keys)
	}
}

func TestGetKVStats(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	req := httptest.NewRequest(http.MethodGet, "/kv/_stats", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK got %d", res.StatusCode)
	}

	var stats map[string]int64
	if err := json.NewDecoder(res.Body).Decode(&stats); err != nil {
		t.Fatalf("decode response error: %v", err)
	}

	if stats["mock_stats"] != 42 {
		t.Errorf("unexpected stats value: %v", stats)
	}
}

func TestRateLimiting(t *testing.T) {
	// Allow limit 2 requests per client, third should be blocked
	handler, _, limiter, _ := setupHandler(true, 2)

	req := httptest.NewRequest(http.MethodGet, "/kv", nil)
	rec := httptest.NewRecorder()

	// 1st request allowed
	handler.ServeHTTP(rec, req)
	if rec.Result().StatusCode != http.StatusOK {
		t.Errorf("expected 1st request allowed")
	}

	// 2nd request allowed
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Result().StatusCode != http.StatusOK {
		t.Errorf("expected 2nd request allowed")
	}

	// 3rd request blocked
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Result().StatusCode != http.StatusTooManyRequests {
		t.Errorf("expected 3rd request blocked with 429")
	}

	// Reset limiter and try again
	limiter.Reset()
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Result().StatusCode != http.StatusOK {
		t.Errorf("expected request allowed after reset")
	}
}

func TestInvalidHTTPMethod(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	req := httptest.NewRequest(http.MethodPost, "/kv/foo", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 Method Not Allowed got %d", res.StatusCode)
	}

	allow := res.Header.Get("Allow")
	if allow != "GET, PUT, DELETE" {
		t.Errorf("expected Allow header 'GET, PUT, DELETE', got '%s'", allow)
	}
}

func TestKeyValidationRejectsInvalidKeys(t *testing.T) {
	handler, _, _, _ := setupHandler(true, 0)

	invalidKeys := []string{"", "foo/bar", "foo..bar", "..", "foo/../bar"}

	for _, key := range invalidKeys {
		req := httptest.NewRequest(http.MethodGet, "/kv/"+key, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Result().StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 for key '%s', got %d", key, rec.Result().StatusCode)
		}
	}
}