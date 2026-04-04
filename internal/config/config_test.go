// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadValid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte(`
server:
  listen: ":9090"
api:
  url: "http://localhost:8080"
  key: "testkey"
  timeout: 5
auth:
  password: "secret123"
session:
  secret: "mysecret"
  max_age: 7200
logging:
  level: "debug"
`), 0644)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Listen != ":9090" {
		t.Errorf("listen = %q, want :9090", cfg.Server.Listen)
	}
	if cfg.API.Timeout != 5 {
		t.Errorf("timeout = %d, want 5", cfg.API.Timeout)
	}
	if cfg.Session.MaxAge != 7200 {
		t.Errorf("max_age = %d, want 7200", cfg.Session.MaxAge)
	}
}

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte(`
auth:
  password: "pass"
session:
  secret: "sec"
`), 0644)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Listen != ":8082" {
		t.Errorf("default listen = %q, want :8082", cfg.Server.Listen)
	}
	if cfg.API.URL != "http://127.0.0.1:8080" {
		t.Errorf("default api.url = %q", cfg.API.URL)
	}
}

func TestLoadEnvExpansion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte(`
auth:
  password: "${TEST_UI_PASSWORD}"
session:
  secret: "sec"
`), 0644)

	t.Setenv("TEST_UI_PASSWORD", "envpass")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Auth.Password != "envpass" {
		t.Errorf("password = %q, want envpass", cfg.Auth.Password)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("/nonexistent/path.yaml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{"no password", `session: {secret: "s"}`},
		{"no secret", `auth: {password: "p"}`},
		{"no api url", `auth: {password: "p"}
session: {secret: "s"}
api: {url: ""}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.yaml")
			os.WriteFile(path, []byte(tt.yaml), 0644)
			_, err := Load(path)
			if err == nil {
				t.Error("expected validation error")
			}
		})
	}
}
