// metrics/metrics_test.go
package metrics

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestObserveIncrementsCountsAndLatencies(t *testing.T) {
	r := New()
	route := "/test"
	status := 200
	dur := 50 * time.Millisecond

	r.Observe(route, status, dur)
	r.Observe(route, status, dur)

	key := route + ":" + http.StatusText(status)

	r.mu.Lock()
	count, okCount := r.counts[key]
	latency, okLatency := r.latencies[key]
	r.mu.Unlock()

	if !okCount || count != 2 {
		t.Errorf("expected counts[%s] = 2, got %d", key, count)
	}
	if !okLatency || latency != 2*dur {
		t.Errorf("expected latencies[%s] = %v, got %v", key, 2*dur, latency)
	}
}

func TestHandlerReturnsCorrectJSON(t *testing.T) {
	r := New()
	r.Observe("/route1", 200, 10*time.Millisecond)
	r.Observe("/route2", 404, 20*time.Millisecond)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	handler := r.Handler()
	handler.ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", ct)
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 OK, got %d", res.StatusCode)
	}

	var resp struct {
		Counts   map[string]int           `json:"counts"`
		Latencies map[string]time.Duration `json:"latencies"`
	}

	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		t.Fatalf("error decoding JSON response: %v", err)
	}

	if len(resp.Counts) != 2 || len(resp.Latencies) != 2 {
		t.Errorf("expected 2 counts and latencies, got %d and %d", len(resp.Counts), len(resp.Latencies))
	}
}

func TestHandlerEncodingError(t *testing.T) {
	r := New()
	// Inject invalid data to cause encoding error by using a custom type with MarshalJSON failure
	r.mu.Lock()
	r.counts["bad:key"] = 1
	// Use a map with circular reference or some invalid data is complicated,
	// instead we mock the http.ResponseWriter to forcibly return error on Write
	r.mu.Unlock()

	handler := r.Handler()

	// Custom ResponseWriter that returns error on Write to simulate encoding error
	type badWriter struct{}

	func (b badWriter) Header() http.Header       { return http.Header{} }
	func (b badWriter) Write([]byte) (int, error) { return 0, errors.New("write error") }
	func (b badWriter) WriteHeader(statusCode int) {}

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	bw := badWriter{}

	handler.ServeHTTP(bw, req)
	// We expect no panic, error logged and HTTP 500 response code internally but we cannot verify logs here.
}