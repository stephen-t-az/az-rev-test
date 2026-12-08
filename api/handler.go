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

// statusRecorder wraps ResponseWriter to capture the written status code.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	client := r.Header.Get("X-Forwarded-For")
	if client == "" {
		if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			client = host
		} else {
			client = r.RemoteAddr
		}
	}
	if !h.Limiter.Allow(client) {
		http.Error(w, "rate limited", http.StatusTooManyRequests)
		return
	}

	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	start := time.Now()
	defer func() { h.Metrics.Observe(r.URL.Path, rec.status, time.Since(start)) }()

	key := strings.TrimPrefix(r.URL.Path, "/kv/")
	switch {
	case r.URL.Path == "/kv/_stats":
		writeJSON(rec, http.StatusOK, h.Store.Stats())
	case r.URL.Path == "/kv" && r.Method == http.MethodGet:
		writeJSON(rec, http.StatusOK, h.Store.Keys())
	case r.Method == http.MethodGet:
		v, err := h.Store.Get(key)
		if err != nil {
			http.Error(rec, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(rec, http.StatusOK, map[string]string{"key": key, "value": v})
	case r.Method == http.MethodPut:
		var req putRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(rec, "bad request", http.StatusBadRequest)
			return
		}
		h.Store.Set(key, req.Value, time.Duration(req.TTLSeconds)*time.Second)
		rec.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodDelete:
		if !h.Store.Delete(key) {
			http.Error(rec, "not found", http.StatusNotFound)
			return
		}
		rec.WriteHeader(http.StatusNoContent)
	default:
		http.Error(rec, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
