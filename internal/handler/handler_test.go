// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/RumenDamyanov/apache-waf-ui/internal/api"
	"github.com/RumenDamyanov/apache-waf-ui/internal/session"
)

func setupTest(t *testing.T, apiHandler http.HandlerFunc) (*Handler, *session.Store, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(apiHandler)
	client := api.NewClient(srv.URL, "key", 5*time.Second)
	store := session.NewStore("testsecret", 3600)
	logger := slog.Default()
	h := New(client, store, logger, "testpass")
	return h, store, srv
}

func authenticatedRequest(t *testing.T, store *session.Store, method, path string, body string) *http.Request {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	// Create a session
	w := httptest.NewRecorder()
	store.Create(w, "admin")
	for _, c := range w.Result().Cookies() {
		req.AddCookie(c)
	}
	return req
}

func TestLoginPage(t *testing.T) {
	h, _, srv := setupTest(t, nil)
	defer srv.Close()

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/login", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "apache-waf Login") {
		t.Error("login page should contain 'apache-waf Login'")
	}
}

func TestLoginSuccess(t *testing.T) {
	h, _, srv := setupTest(t, nil)
	defer srv.Close()

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	form := url.Values{"password": {"testpass"}}
	req := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want 303", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/" {
		t.Errorf("location = %q, want /", loc)
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	h, _, srv := setupTest(t, nil)
	defer srv.Close()

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	form := url.Values{"password": {"wrong"}}
	req := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid password") {
		t.Error("should show error message")
	}
}

func TestDashboardRequiresAuth(t *testing.T) {
	h, _, srv := setupTest(t, nil)
	defer srv.Close()

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want 303 redirect", w.Code)
	}
}

func TestDashboard(t *testing.T) {
	h, store, srv := setupTest(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/lists":
			json.NewEncoder(w).Encode([]api.ListInfo{{Name: "block", Entries: 5}})
		case "/health":
			json.NewEncoder(w).Encode(api.HealthStatus{Status: "ok"})
		}
	})
	defer srv.Close()

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := authenticatedRequest(t, store, "GET", "/", "")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "Dashboard") {
		t.Error("dashboard should contain 'Dashboard'")
	}
	if !strings.Contains(body, "block") {
		t.Error("dashboard should contain list name")
	}
}

func TestHealth(t *testing.T) {
	h, _, srv := setupTest(t, nil)
	defer srv.Close()

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
}
