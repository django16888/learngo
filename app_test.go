package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthenticationAndAuthorization(t *testing.T) {
	app := NewApp("test-secret")
	routes := app.Routes()

	t.Run("reject protected route without token", func(t *testing.T) {
		rr := performRequest(routes, http.MethodGet, "/me", "", nil)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rr.Code)
		}
	})

	t.Run("reject invalid login", func(t *testing.T) {
		body := []byte(`{"username":"alice","password":"wrong"}`)
		rr := performRequest(routes, http.MethodPost, "/login", "", body)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rr.Code)
		}
	})

	t.Run("allow authenticated access to /me", func(t *testing.T) {
		token := mustLogin(t, routes, "alice", "alice123")
		rr := performRequest(routes, http.MethodGet, "/me", token, nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
		}

		var payload struct {
			Username string   `json:"username"`
			Roles    []string `json:"roles"`
		}
		if err := json.NewDecoder(rr.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if payload.Username != "alice" {
			t.Fatalf("expected username alice, got %s", payload.Username)
		}
		if len(payload.Roles) == 0 || payload.Roles[0] != "user" {
			t.Fatalf("expected user role, got %v", payload.Roles)
		}
	})

	t.Run("forbid non-admin access to /admin", func(t *testing.T) {
		token := mustLogin(t, routes, "alice", "alice123")
		rr := performRequest(routes, http.MethodGet, "/admin", token, nil)
		if rr.Code != http.StatusForbidden {
			t.Fatalf("expected status %d, got %d", http.StatusForbidden, rr.Code)
		}
	})

	t.Run("allow admin access to /admin", func(t *testing.T) {
		token := mustLogin(t, routes, "admin", "admin123")
		rr := performRequest(routes, http.MethodGet, "/admin", token, nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
		}
	})
}

func mustLogin(t *testing.T, routes http.Handler, username, password string) string {
	t.Helper()

	reqBody := []byte(`{"username":"` + username + `","password":"` + password + `"}`)
	rr := performRequest(routes, http.MethodPost, "/login", "", reqBody)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected login status %d, got %d", http.StatusOK, rr.Code)
	}

	var payload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&payload); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}
	if payload.AccessToken == "" {
		t.Fatal("expected access_token in response")
	}

	return payload.AccessToken
}

func performRequest(routes http.Handler, method, targetPath, token string, body []byte) *httptest.ResponseRecorder {
	requestBody := bytes.NewBuffer(body)
	req := httptest.NewRequest(method, targetPath, requestBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rr := httptest.NewRecorder()
	routes.ServeHTTP(rr, req)
	return rr
}
