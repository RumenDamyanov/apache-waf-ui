// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestServer(handler http.HandlerFunc) (*httptest.Server, *Client) {
	srv := httptest.NewServer(handler)
	c := NewClient(srv.URL, "testkey", 5*time.Second)
	return srv, c
}

func TestGetLists(t *testing.T) {
	srv, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/lists" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer testkey" {
			t.Error("missing auth header")
		}
		json.NewEncoder(w).Encode([]ListInfo{{Name: "block", Entries: 5}})
	})
	defer srv.Close()

	lists, err := c.GetLists()
	if err != nil {
		t.Fatalf("GetLists: %v", err)
	}
	if len(lists) != 1 || lists[0].Name != "block" {
		t.Errorf("unexpected lists: %v", lists)
	}
}

func TestGetList(t *testing.T) {
	srv, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(ListDetail{Name: "block", Entries: []string{"10.0.0.1"}})
	})
	defer srv.Close()

	d, err := c.GetList("block")
	if err != nil {
		t.Fatalf("GetList: %v", err)
	}
	if len(d.Entries) != 1 {
		t.Errorf("expected 1 entry, got %d", len(d.Entries))
	}
}

func TestAddEntry(t *testing.T) {
	srv, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		w.WriteHeader(http.StatusCreated)
	})
	defer srv.Close()

	if err := c.AddEntry("block", "10.0.0.1"); err != nil {
		t.Fatalf("AddEntry: %v", err)
	}
}

func TestRemoveEntry(t *testing.T) {
	srv, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	defer srv.Close()

	if err := c.RemoveEntry("block", "10.0.0.1"); err != nil {
		t.Fatalf("RemoveEntry: %v", err)
	}
}

func TestHealth(t *testing.T) {
	srv, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(HealthStatus{Status: "ok"})
	})
	defer srv.Close()

	h, err := c.Health()
	if err != nil {
		t.Fatalf("Health: %v", err)
	}
	if h.Status != "ok" {
		t.Errorf("status = %q, want ok", h.Status)
	}
}

func TestAPIError(t *testing.T) {
	srv, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("forbidden"))
	})
	defer srv.Close()

	_, err := c.GetLists()
	if err == nil {
		t.Fatal("expected error for 403")
	}
}

func TestUserAgent(t *testing.T) {
	srv, c := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); ua != "apache-waf-ui/1.0" {
			t.Errorf("User-Agent = %q, want apache-waf-ui/1.0", ua)
		}
		json.NewEncoder(w).Encode(HealthStatus{Status: "ok"})
	})
	defer srv.Close()

	c.Health()
}
