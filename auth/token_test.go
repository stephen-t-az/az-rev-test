// auth/token_test.go
package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireTokenGetPassesWithoutToken(t *testing.T) {
	called := false
	handler := RequireToken("secret", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if !called {
		t.Error("expected next handler to be called for GET")
	}
	if rec.Result().StatusCode != http.StatusOK {
		t.Errorf("expected status 200 OK, got %d", rec.Result().StatusCode)
	}
}

func TestRequireTokenMutatingRequiresCorrectToken(t *testing.T) {
	called := false
	handler := RequireToken("secret", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if !called {
		t.Error("expected next handler to be called for correct token")
	}
	if rec.Result().StatusCode != http.StatusOK {
		t.Errorf("expected status 200 OK, got %d", rec.Result().StatusCode)
	}
}

func TestRequireTokenMutatingRejectsIncorrectToken(t *testing.T) {
	called := false
	handler := RequireToken("secret", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Set("Authorization", "Bearer wrongtoken")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if called {
		t.Error("expected next handler NOT to be called for incorrect token")
	}
	if rec.Result().StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401 Unauthorized, got %d", rec.Result().StatusCode)
	}
}

func TestRequireTokenMutatingRejectsMissingToken(t *testing.T) {
	called := false
	handler := RequireToken("secret", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	// No Authorization header set
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if called {
		t.Error("expected next handler NOT to be called for missing token")
	}
	if rec.Result().StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401 Unauthorized, got %d", rec.Result().StatusCode)
	}
}