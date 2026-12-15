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

type sessions struct {
	mu     sync.RWMutex
	tokens map[string]struct{}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *sessions) open(w http.ResponseWriter, r *http.Request) {
	initial := profile{Animo: 12, Rango: 1}
	if cookie, err := r.Cookie(sessionName); err == nil {
		s.mu.RLock()
		_, found := s.tokens[cookie.Value]
		s.mu.RUnlock()
		if found {
			writeJSON(w, http.StatusOK, initial)
			return
		}
	}

	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	token := hex.EncodeToString(secret[:])
	s.mu.Lock()
	s.tokens[token] = struct{}{}
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: sessionName, Value: token, Path: "/api/v1", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil})
	writeJSON(w, http.StatusCreated, initial)
}
