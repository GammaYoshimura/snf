package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
)

const sessionName = "snf_session"

type profile struct {
	Animo    int `json:"animo"`
	Sellos   int `json:"sellos"`
	Rango    int `json:"rango"`
	Light    int `json:"light"`
	Revision int `json:"revision"`
}

type player struct {
	mu      sync.Mutex
	profile profile
}

func (p *player) snapshot() profile {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.profile
}

type sessions struct {
	mu     sync.RWMutex
	tokens map[string]*player
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *sessions) playerFor(r *http.Request) *player {
	cookie, err := r.Cookie(sessionName)
	if err != nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tokens[cookie.Value]
}

func (s *sessions) open(w http.ResponseWriter, r *http.Request) {
	if found := s.playerFor(r); found != nil {
		writeJSON(w, http.StatusOK, found.snapshot())
		return
	}
	initial := profile{Animo: 12, Rango: 1}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	token := hex.EncodeToString(secret[:])
	s.mu.Lock()
	s.tokens[token] = &player{profile: initial}
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: sessionName, Value: token, Path: "/api/v1", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil})
	writeJSON(w, http.StatusCreated, initial)
}

func (s *sessions) me(w http.ResponseWriter, r *http.Request) {
	p := s.requirePlayer(w, r)
	if p != nil {
		writeJSON(w, http.StatusOK, p.snapshot())
	}
}

func (s *sessions) requirePlayer(w http.ResponseWriter, r *http.Request) *player {
	p := s.playerFor(r)
	if p == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
	}
	return p
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}
