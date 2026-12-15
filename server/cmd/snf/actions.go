package main

import (
	"encoding/json"
	"io"
	"net/http"
)

type tripRequest struct {
	Route string `json:"route"`
}

type tripResult struct {
	Events  []string `json:"events"`
	Won     bool     `json:"won"`
	Reward  int      `json:"reward"`
	Profile profile  `json:"profile"`
}

func (s *sessions) travel(runtime gameRuntime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := s.requirePlayer(w, r)
		if p == nil {
			return
		}

		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		decoder.DisallowUnknownFields()
		var input tripRequest
		if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF || (input.Route != "farol" && input.Route != "boya") {
			writeError(w, http.StatusBadRequest, "invalid_request")
			return
		}

		p.mu.Lock()
		outcome := runtime.resolve(input.Route, p.profile.Light)
		reward := 1
		if outcome.Won {
			reward = 3
		}
		p.profile.Sellos += reward
		p.profile.Revision++
		result := tripResult{outcome.Events, outcome.Won, reward, p.profile}
		p.mu.Unlock()
		writeJSON(w, http.StatusOK, result)
	}
}

func (s *sessions) upgrade(w http.ResponseWriter, r *http.Request) {
	p := s.requirePlayer(w, r)
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.profile.Sellos < 1 {
		p.mu.Unlock()
		writeError(w, http.StatusConflict, "insufficient_seals")
		return
	}
	p.profile.Sellos--
	p.profile.Light++
	p.profile.Revision++
	state := p.profile
	p.mu.Unlock()
	writeJSON(w, http.StatusOK, state)
}
