// Package api exposes the store over HTTP.
package api

import (
	"encoding/json"
	"log"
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
	var client string
	// Enhanced client IP extraction considering X-Forwarded-For with caution
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// Use first IP in X-Forwarded-For header
		parts := strings.Split(xff, ",")
		client = strings.TrimSpace(parts[0])
	} else if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		client = host
	} else {
		client = r.RemoteAddr
	}
	if !h.Limiter.Allow(client) {
		http.Error(w, "rate limited", http.StatusTooManyRequests)
		return
	}

	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	start := time.Now()
	defer func() {
		// Normalize route key to reduce high cardinality by replacing keys with placeholder
		routeKey := r.URL.Path
		if strings.HasPrefix(routeKey, "/kv/") {
			routeKey = "/kv/{key}"
		}
		h.Metrics.Observe(routeKey, rec.status, time.Since(start))
	}()

	key := strings.TrimPrefix(r.URL.Path, "/kv/")

	// Validate key format helper
	validateKey := func(k string) bool {
		if k == "" {
			return false
		}
		// Reject keys containing slash or path traversal sequences
		if strings.Contains(k, "/") || strings.Contains(k, "..") {
			return false
		}
		return true
	}

	switch {
	case r.URL.Path == "/kv/_stats":
		writeJSON(rec, http.StatusOK, h.Store.Stats())
	case r.URL.Path == "/kv" && r.Method == http.MethodGet:
		writeJSON(rec, http.StatusOK, h.Store.Keys())
	case r.Method == http.MethodGet:
		if !validateKey(key) {
			http.Error(rec, "invalid or empty key", http.StatusBadRequest)
			return
		}
		v, err := h.Store.Get(key)
		if err != nil {
			if err == store.ErrNotFound {
				http.Error(rec, "not found", http.StatusNotFound)
			} else {
				http.Error(rec, "internal server error", http.StatusInternalServerError)
			}
			return
		}
		writeJSON(rec, http.StatusOK, map[string]string{"key": key, "value": v})
	case r.Method == http.MethodPut:
		if !validateKey(key) {
			http.Error(rec, "invalid or empty key", http.StatusBadRequest)
			return
		}
		// Limit request body size to prevent abuse
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB max
		defer r.Body.Close()
		var req putRequest
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			http.Error(rec, "invalid JSON body", http.StatusBadRequest)
			return
		}
		if req.Value == "" {
			http.Error(rec, "value field is required", http.StatusBadRequest)
			return
		}
		if req.TTLSeconds < 0 || req.TTLSeconds > 86400 {
			http.Error(rec, "ttl_seconds must be non-negative and less than or equal to 86400", http.StatusBadRequest)
			return
		}
		if err := h.Store.Set(key, req.Value, time.Duration(req.TTLSeconds)*time.Second); err != nil {
			http.Error(rec, "failed to set value", http.StatusInternalServerError)
			return
		}
		rec.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodDelete:
		if !validateKey(key) {
			http.Error(rec, "invalid or empty key", http.StatusBadRequest)
			return
		}
		if !h.Store.Delete(key) {
			http.Error(rec, "not found", http.StatusNotFound)
			return
		}
		rec.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		http.Error(rec, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON: encode error: %v", err)
		http.Error(w, "failed to encode json response", http.StatusInternalServerError)
	}
}
