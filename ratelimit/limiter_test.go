// ratelimit/limiter_test.go
package ratelimit

import (
	"testing"
	"time"
)

func TestAllowStrictLimit(t *testing.T) {
	limit := 3
	window := time.Minute
	limiter := New(limit, window)
	clientKey := "client1"

	// Allow limit requests
	for i := 0; i < limit; i++ {
		allowed := limiter.Allow(clientKey)
		if !allowed {
			t.Errorf("expected Allow to return true on request %d", i+1)
		}
	}

	// Next request should be blocked
	if limiter.Allow(clientKey) {
		t.Error("expected Allow to return false after reaching limit")
	}
}

func TestAllowWindowReset(t *testing.T) {
	limiter := New(1, 50*time.Millisecond)
	clientKey := "client1"

	if !limiter.Allow(clientKey) {
		t.Error("expected first Allow to return true")
	}

	if limiter.Allow(clientKey) {
		t.Error("expected second Allow to return false within window")
	}

	// Wait for window to expire
	time.Sleep(60 * time.Millisecond)

	if !limiter.Allow(clientKey) {
		t.Error("expected Allow to return true after window reset")
	}
}

func TestResetClearsState(t *testing.T) {
	limiter := New(1, time.Minute)
	clientKey := "client1"

	if !limiter.Allow(clientKey) {
		t.Error("expected first Allow to return true")
	}

	if limiter.Allow(clientKey) {
		t.Error("expected second Allow to return false")
	}

	limiter.Reset()

	// After reset, should allow again
	if !limiter.Allow(clientKey) {
		t.Error("expected Allow to return true after reset")
	}
}