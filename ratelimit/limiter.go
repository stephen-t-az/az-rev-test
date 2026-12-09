// Package ratelimit implements a per-client fixed-window rate limiter.
package ratelimit

import (
	"sync"
	"time"
)

// Limiter allows up to Limit requests per Window for each client key.
type Limiter struct {
	Limit  int
	Window time.Duration

	mu      sync.Mutex
	windows map[string]*window
}

type window struct {
	start time.Time
	count int
}

// New returns a limiter allowing limit requests per window.
func New(limit int, w time.Duration) *Limiter {
	return &Limiter{Limit: limit, Window: w, windows: map[string]*window{}}
}

// Reset forgets all client windows, e.g. after a config reload.
func (l *Limiter) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.windows = map[string]*window{}
}

// Allow reports whether the client identified by key may make a request now.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	w, ok := l.windows[key]
	if !ok || now.Sub(w.start) > l.Window {
		l.windows[key] = &window{start: now, count: 1}
		return true
	}
	if w.count < l.Limit {
		w.count++
		return true
	}
	return false
}
