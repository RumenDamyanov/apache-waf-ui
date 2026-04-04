// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateAndValidate(t *testing.T) {
	store := NewStore("testsecret", 3600)

	w := httptest.NewRecorder()
	store.Create(w, "admin")

	// Extract cookie from response
	resp := w.Result()
	cookies := resp.Cookies()
	if len(cookies) == 0 {
		t.Fatal("no cookie set")
	}

	// Validate with that cookie
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(cookies[0])
	user, ok := store.Validate(req)
	if !ok {
		t.Fatal("expected valid session")
	}
	if user != "admin" {
		t.Errorf("user = %q, want admin", user)
	}
}

func TestValidateNoCookie(t *testing.T) {
	store := NewStore("testsecret", 3600)
	req := httptest.NewRequest("GET", "/", nil)
	_, ok := store.Validate(req)
	if ok {
		t.Error("expected invalid session when no cookie")
	}
}

func TestValidateInvalidSignature(t *testing.T) {
	store := NewStore("testsecret", 3600)
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{
		Name:  "apache_waf_session",
		Value: "fakeid.fakesig",
	})
	_, ok := store.Validate(req)
	if ok {
		t.Error("expected invalid session for bad signature")
	}
}

func TestDestroy(t *testing.T) {
	store := NewStore("testsecret", 3600)

	w := httptest.NewRecorder()
	store.Create(w, "admin")
	cookies := w.Result().Cookies()

	// Destroy
	w2 := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(cookies[0])
	store.Destroy(w2, req)

	// Validate should fail
	req2 := httptest.NewRequest("GET", "/", nil)
	req2.AddCookie(cookies[0])
	_, ok := store.Validate(req2)
	if ok {
		t.Error("expected invalid session after destroy")
	}
}

func TestExpiredSession(t *testing.T) {
	store := NewStore("testsecret", -1) // max_age = -1 → already expired

	w := httptest.NewRecorder()
	store.Create(w, "admin")
	cookies := w.Result().Cookies()

	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(cookies[0])
	_, ok := store.Validate(req)
	if ok {
		t.Error("expected expired session")
	}
}
