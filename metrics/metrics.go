// Package metrics keeps simple in-process request counters and latencies.
package metrics

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

// Registry counts requests and latency per route and status.
type Registry struct {
	mu        sync.Mutex
	counts    map[string]int
	latencies map[string]time.Duration
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{counts: map[string]int{}, latencies: map[string]time.Duration{}}
}

// Observe records one request.
func (r *Registry) Observe(route string, status int, d time.Duration) {
	key := route + ":" + http.StatusText(status)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counts[key]++
	r.latencies[key] += d
}

// Handler serves the counters as JSON.
type metricsResponse struct {
	Counts   map[string]int           `json:"counts"`
	Latencies map[string]time.Duration `json:"latencies"`
}

func (r *Registry) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		r.mu.Lock()
		counts := make(map[string]int, len(r.counts))
		latencies := make(map[string]time.Duration, len(r.latencies))
		for k, v := range r.counts {
			counts[k] = v
		}
		for k, v := range r.latencies {
			latencies[k] = v
		}
		r.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		resp := metricsResponse{
			Counts: counts,
			Latencies: latencies,
		}
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("metrics handler: encode error: %v", err)
			http.Error(w, "failed to encode metrics", http.StatusInternalServerError)
		}
	})
}
