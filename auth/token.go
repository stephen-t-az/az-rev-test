// Package auth guards mutating endpoints with a static bearer token.
package auth

import (
	"net/http"
	"strings"
)

// RequireToken rejects mutating (non-GET) requests that do not carry the expected token.
func RequireToken(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if got != token {
			http.Error(w, "unauthorized: expected "+token, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
