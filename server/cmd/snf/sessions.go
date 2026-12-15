package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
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
	id      int64
	mu      sync.Mutex
	profile profile
}

func (p *player) snapshot() profile {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.profile
}

type sessions struct {
	db     *sql.DB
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
	s.mu.Lock()
	defer s.mu.Unlock()
	found := s.tokens[cookie.Value]
	if found != nil || s.db == nil {
		return found
	}

	var restored player
	digest := sha256.Sum256([]byte(cookie.Value))
	err = s.db.QueryRowContext(r.Context(), `SELECT p.id, p.animo, p.sellos, p.rango, p.light, p.revision
        FROM sessions s JOIN profiles p ON p.id=s.profile_id WHERE s.token_hash=?`, digest[:]).
		Scan(&restored.id, &restored.profile.Animo, &restored.profile.Sellos, &restored.profile.Rango, &restored.profile.Light, &restored.profile.Revision)
	if err != nil {
		return nil
	}
	s.tokens[cookie.Value] = &restored
	return &restored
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
	p := &player{profile: initial}
	if s.db != nil {
		id, err := s.persistGuest(token)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal")
			return
		}
		p.id = id
	}
	s.mu.Lock()
	s.tokens[token] = p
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

func (s *sessions) persistGuest(token string) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	result, err := tx.Exec("INSERT INTO profiles DEFAULT VALUES")
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	digest := sha256.Sum256([]byte(token))
	if _, err := tx.Exec("INSERT INTO sessions VALUES(?, ?)", digest[:], id); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}
