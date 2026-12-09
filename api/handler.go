// Package api exposes the store over HTTP.
package api

import (
	"bytes"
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
	// Enhanced client IP extraction considering X-Forwarded-For with caution and validation
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// Use first IP in X-Forwarded-For header
		parts := strings.Split(xff, ",")
		client = strings.TrimSpace(parts[0])
		// Validate client IP
		if net.ParseIP(client) == nil {
			http.Error(w, "invalid client IP", http.StatusBadRequest)
			return
		}
	} else if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		client = host
	} else {
		client = r.RemoteAddr
	}
	if client == "" {
		http.Error(w, "invalid client IP", http.StatusBadRequest)
		return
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
		// Additional check for allowed characters and length can be added here
		if len(k) > 256 {
			return false
		}
		return true
	}

	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("panic recovered in handler: %v", rec)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	}()

	switch {
	case r.URL.Path == "/kv/_stats":
		stats := h.Store.Stats()
		if stats == nil {
			http.Error(rec, "failed to retrieve stats", http.StatusInternalServerError)
			return
		}
		writeJSON(rec, http.StatusOK, stats)
	case r.URL.Path == "/kv" && strings.ToUpper(r.Method) == http.MethodGet:
		keys := h.Store.Keys()
		if keys == nil {
			http.Error(rec, "failed to retrieve keys", http.StatusInternalServerError)
			return
		}
		writeJSON(rec, http.StatusOK, keys)
	case strings.ToUpper(r.Method) == http.MethodGet:
		if !validateKey(key) {
			http.Error(rec, "invalid or empty key", http.StatusBadRequest)
			return
		}
		v, err := h.Store.Get(key)
		if err != nil {
			if err == store.ErrNotFound {
				http.Error(rec, "not found", http.StatusNotFound)
			} else {
				log.Printf("Store.Get error: %v", err)
				http.Error(rec, "internal server error", http.StatusInternalServerError)
			}
			return
		}
		writeJSON(rec, http.StatusOK, map[string]string{"key": key, "value": v})
	case strings.ToUpper(r.Method) == http.MethodPut:
		if !validateKey(key) {
			http.Error(rec, "invalid or empty key", http.StatusBadRequest)
			return
		}
		// Limit request body size to prevent abuse
		r.Body = http.MaxBytesReader(rec, r.Body, 1<<20) // 1 MB max
		defer r.Body.Close()
		var req putRequest
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			if strings.Contains(err.Error(), "http: request body too large") {
				http.Error(rec, "request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(rec, "invalid JSON body", http.StatusBadRequest)
			return
		}
		// Check for multiple JSON objects
		if dec.More() {
			http.Error(rec, "multiple JSON objects in request body", http.StatusBadRequest)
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
	case strings.ToUpper(r.Method) == http.MethodDelete:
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
	buf := new(bytes.Buffer)
	if err := json.NewEncoder(buf).Encode(v); err != nil {
		log.Printf("writeJSON: encode error: %v", err)
		http.Error(w, "failed to encode json response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("writeJSON: write error: %v", err)
	}
}
}
