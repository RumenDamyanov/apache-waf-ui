// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package session

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

const cookieName = "apache_waf_session"

type Store struct {
	secret []byte
	maxAge int
	mu     sync.RWMutex
	data   map[string]sessionData
}

type sessionData struct {
	user      string
	expiresAt time.Time
}

func NewStore(secret string, maxAge int) *Store {
	return &Store{
		secret: []byte(secret),
		maxAge: maxAge,
		data:   make(map[string]sessionData),
	}
}

// Create generates a new session for the user and sets the cookie.
func (s *Store) Create(w http.ResponseWriter, user string) {
	id := s.generateID()
	s.mu.Lock()
	s.data[id] = sessionData{
		user:      user,
		expiresAt: time.Now().Add(time.Duration(s.maxAge) * time.Second),
	}
	s.mu.Unlock()

	sig := s.sign(id)
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    id + "." + sig,
		Path:     "/",
		MaxAge:   s.maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

// Validate checks if the request has a valid session cookie.
func (s *Store) Validate(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return "", false
	}

	parts := splitCookie(cookie.Value)
	if parts == nil {
		return "", false
	}
	id, sig := parts[0], parts[1]

	if !hmac.Equal([]byte(s.sign(id)), []byte(sig)) {
		return "", false
	}

	s.mu.RLock()
	sd, ok := s.data[id]
	s.mu.RUnlock()
	if !ok || time.Now().After(sd.expiresAt) {
		return "", false
	}

	return sd.user, true
}

// Destroy removes the session.
func (s *Store) Destroy(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return
	}
	parts := splitCookie(cookie.Value)
	if parts != nil {
		s.mu.Lock()
		delete(s.data, parts[0])
		s.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
}

func (s *Store) generateID() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Store) sign(id string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(id))
	return hex.EncodeToString(mac.Sum(nil))
}

func splitCookie(val string) []string {
	for i := len(val) - 1; i >= 0; i-- {
		if val[i] == '.' {
			return []string{val[:i], val[i+1:]}
		}
	}
	return nil
}
