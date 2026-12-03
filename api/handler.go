// Package api exposes the store over HTTP.
package api

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"

	"az-rev-test/metrics"
	"az-rev-test/ratelimit"
	"az-rev-test/store"
)

// Handler serves GET/PUT/DELETE /kv/{key} and GET /kv.
type Handler struct {
	Store   *store.Store
	Limiter *ratelimit.Limiter
	Metrics *metrics.Registry
}

type putRequest struct {
	Value      string `json:"value"`
	TTLSeconds int    `json:"ttl_seconds"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	client := r.Header.Get("X-Forwarded-For")
	if client == "" {
		client, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	if !h.Limiter.Allow(client) {
		http.Error(w, "rate limited", http.StatusTooManyRequests)
		return
	}

	start := time.Now()
	defer h.Metrics.Observe(r.URL.Path, http.StatusOK, time.Since(start))

	key := strings.TrimPrefix(r.URL.Path, "/kv/")
	switch {
	case r.URL.Path == "/kv/_stats":
		writeJSON(w, http.StatusOK, h.Store.Stats())
	case r.URL.Path == "/kv" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, h.Store.Keys())
	case r.Method == http.MethodGet:
		v, err := h.Store.Get(key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"key": key, "value": v})
	case r.Method == http.MethodPut:
		var req putRequest
		json.NewDecoder(r.Body).Decode(&req)
		h.Store.Set(key, req.Value, time.Duration(req.TTLSeconds))
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodDelete:
		if !h.Store.Delete(key) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
