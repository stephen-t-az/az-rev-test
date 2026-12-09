// main_integration_test.go
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"az-rev-test/api"
	"az-rev-test/auth"
	"az-rev-test/metrics"
	"az-rev-test/ratelimit"
	"az-rev-test/store"
)

func setupServerWithToken(t *testing.T, token string) *httptest.Server {
	st := store.New()
	mr := metrics.New()
	lim := ratelimit.New(100, time.Minute)
	h := &api.Handler{
		Store:   st,
		Metrics: mr,
		Limiter: lim,
	}
	mux := http.NewServeMux()
	mux.Handle("/kv", auth.RequireToken(token, h))
	mux.Handle("/kv/", auth.RequireToken(token, h))
	mux.Handle("/metrics", mr.Handler())

	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func TestMutatingEndpointsRequireToken(t *testing.T) {
	token := "secret"
	ts := setupServerWithToken(t, token)

	// PUT without token
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/kv/key", strings.NewReader(`{"value":"v","ttl_seconds":10}`))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT request failed: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 Unauthorized without token, got %d", resp.StatusCode)
	}

	// PUT with wrong token
	req, _ = http.NewRequest(http.MethodPut, ts.URL+"/kv/key", strings.NewReader(`{"value":"v","ttl_seconds":10}`))
	req.Header.Set("Authorization", "Bearer wrong")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT request failed: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 Unauthorized with wrong token, got %d", resp.StatusCode)
	}

	// PUT with correct token
	req, _ = http.NewRequest(http.MethodPut, ts.URL+"/kv/key", strings.NewReader(`{"value":"v","ttl_seconds":10}`))
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT request failed: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected 204 No Content with correct token, got %d", resp.StatusCode)
	}
}

func TestMetricsEndpointAccessible(t *testing.T) {
	token := "secret"
	ts := setupServerWithToken(t, token)

	resp, err := http.Get(ts.URL + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK from /metrics, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", ct)
	}

	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		t.Errorf("failed to decode JSON from /metrics: %v", err)
	}
}

func TestKVEndpointsRequireToken(t *testing.T) {
	token := "secret"
	ts := setupServerWithToken(t, token)

	// GET without token allowed
	resp, err := http.Get(ts.URL + "/kv")
	if err != nil {
		t.Fatalf("GET /kv request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK from /kv GET without token, got %d", resp.StatusCode)
	}

	// GET with token
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/kv", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /kv request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK from /kv GET with token, got %d", resp.StatusCode)
	}
}

func TestMainExitsIfAPITokenMissing(t *testing.T) {
	// Backup and clear API_TOKEN env var
	orig := os.Getenv("API_TOKEN")
	os.Unsetenv("API_TOKEN")
	defer os.Setenv("API_TOKEN", orig)

	ch := make(chan int, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- 1
			} else {
				ch <- 0
			}
		}()
		main()
		ch <- 0
	}()

	select {
	case code := <-ch:
		if code == 0 {
			t.Error("expected main to exit (log.Fatal) if API_TOKEN missing")
		}
	case <-time.After(1 * time.Second):
		t.Error("timeout waiting for main to exit")
	}
}