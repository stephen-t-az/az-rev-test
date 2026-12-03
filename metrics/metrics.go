// Package metrics keeps simple in-process request counters and latencies.
package metrics

import (
	"encoding/json"
	"net/http"
	"time"
)

// Registry counts requests and latency per route and status.
type Registry struct {
	counts    map[string]int
	latencies map[string]time.Duration
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{counts: map[string]int{}}
}

// Observe records one request.
func (r *Registry) Observe(route string, status int, d time.Duration) {
	key := route + ":" + http.StatusText(status)
	r.counts[key]++
	r.latencies[key] += d
}

// Handler serves the counters as JSON.
func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(r.counts)
	})
}
