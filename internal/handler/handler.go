// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package handler

import (
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"strings"

	"github.com/RumenDamyanov/apache-waf-ui/internal/api"
	"github.com/RumenDamyanov/apache-waf-ui/internal/session"
)

//go:embed templates
var templateFS embed.FS

type Handler struct {
	api      *api.Client
	sessions *session.Store
	logger   *slog.Logger
	password string
	tmpl     *template.Template
}

func New(apiClient *api.Client, sessions *session.Store, logger *slog.Logger, password string) *Handler {
	tmpl := template.Must(template.ParseFS(templateFS,
		"templates/layouts/*.html",
		"templates/pages/*.html",
	))
	return &Handler{
		api:      apiClient,
		sessions: sessions,
		logger:   logger,
		password: password,
		tmpl:     tmpl,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.handleDashboard)
	mux.HandleFunc("GET /login", h.handleLoginPage)
	mux.HandleFunc("POST /login", h.handleLogin)
	mux.HandleFunc("POST /logout", h.handleLogout)
	mux.HandleFunc("GET /lists", h.handleLists)
	mux.HandleFunc("GET /lists/{name}", h.handleListDetail)
	mux.HandleFunc("POST /lists/{name}/entries", h.handleAddEntry)
	mux.HandleFunc("POST /lists/{name}/entries/{ip}/delete", h.handleRemoveEntry)
	mux.HandleFunc("POST /reload", h.handleReload)
	mux.HandleFunc("GET /health", h.handleHealth)
}

func (h *Handler) requireAuth(w http.ResponseWriter, r *http.Request) (string, bool) {
	user, ok := h.sessions.Validate(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return "", false
	}
	return user, true
}

func (h *Handler) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	h.render(w, "login.html", nil)
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	password := r.FormValue("password")
	if password != h.password {
		h.render(w, "login.html", map[string]any{"Error": "Invalid password"})
		return
	}
	h.sessions.Create(w, "admin")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) handleLogout(w http.ResponseWriter, r *http.Request) {
	h.sessions.Destroy(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAuth(w, r); !ok {
		return
	}
	lists, err := h.api.GetLists()
	if err != nil {
		h.logger.Error("failed to get lists", "error", err)
		h.render(w, "dashboard.html", map[string]any{"Error": "Failed to load lists"})
		return
	}
	total := 0
	for _, l := range lists {
		total += l.Entries
	}
	health, _ := h.api.Health()
	apiStatus := "unknown"
	if health != nil {
		apiStatus = health.Status
	}
	h.render(w, "dashboard.html", map[string]any{
		"Lists":     lists,
		"Total":     total,
		"APIStatus": apiStatus,
	})
}

func (h *Handler) handleLists(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAuth(w, r); !ok {
		return
	}
	lists, err := h.api.GetLists()
	if err != nil {
		h.logger.Error("failed to get lists", "error", err)
		h.render(w, "lists.html", map[string]any{"Error": "Failed to load lists"})
		return
	}
	h.render(w, "lists.html", map[string]any{"Lists": lists})
}

func (h *Handler) handleListDetail(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAuth(w, r); !ok {
		return
	}
	name := r.PathValue("name")
	detail, err := h.api.GetList(name)
	if err != nil {
		h.logger.Error("failed to get list", "name", name, "error", err)
		http.Error(w, "list not found", http.StatusNotFound)
		return
	}
	h.render(w, "list_detail.html", map[string]any{
		"List":    detail,
		"Success": r.URL.Query().Get("success"),
	})
}

func (h *Handler) handleAddEntry(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAuth(w, r); !ok {
		return
	}
	name := r.PathValue("name")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	ip := strings.TrimSpace(r.FormValue("ip"))
	if ip == "" {
		http.Redirect(w, r, "/lists/"+name, http.StatusSeeOther)
		return
	}
	if err := h.api.AddEntry(name, ip); err != nil {
		h.logger.Error("failed to add entry", "list", name, "ip", ip, "error", err)
	}
	http.Redirect(w, r, "/lists/"+name+"?success=added", http.StatusSeeOther)
}

func (h *Handler) handleRemoveEntry(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAuth(w, r); !ok {
		return
	}
	name := r.PathValue("name")
	ip := r.PathValue("ip")
	if err := h.api.RemoveEntry(name, ip); err != nil {
		h.logger.Error("failed to remove entry", "list", name, "ip", ip, "error", err)
	}
	http.Redirect(w, r, "/lists/"+name+"?success=removed", http.StatusSeeOther)
}

func (h *Handler) handleReload(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAuth(w, r); !ok {
		return
	}
	if err := h.api.Reload(); err != nil {
		h.logger.Error("failed to reload", "error", err)
	}
	http.Redirect(w, r, "/?success=reloaded", http.StatusSeeOther)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, name, data); err != nil {
		h.logger.Error("template render failed", "template", name, "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
