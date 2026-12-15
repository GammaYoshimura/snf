package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"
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

type gameChange struct {
	profile profile
	payload any
	delta   int
	at      time.Time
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

		s.apply(w, r, p, input.Route, func(state profile) (gameChange, bool) {
			outcome := runtime.resolve(input.Route, state.Light)
			reward := 1
			if outcome.Won {
				reward = 3
			}
			state.Sellos += reward
			state.Revision++
			result := tripResult{outcome.Events, outcome.Won, reward, state}
			return gameChange{state, result, reward, outcome.At}, true
		})
	}
}

func (s *sessions) upgrade(w http.ResponseWriter, r *http.Request) {
	p := s.requirePlayer(w, r)
	if p == nil {
		return
	}
	s.apply(w, r, p, "light", func(state profile) (gameChange, bool) {
		if state.Sellos < 1 {
			return gameChange{}, false
		}
		state.Sellos--
		state.Light++
		state.Revision++
		return gameChange{state, state, -1, liveRuntime().now().UTC()}, true
	})
}

func (s *sessions) apply(w http.ResponseWriter, r *http.Request, p *player, action string, calculate func(profile) (gameChange, bool)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	key, valid := actionKey(r, action)
	if !valid {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	if key.value != "" && s.db != nil {
		previous, err := s.readReceipt(r.Context(), p.id, key)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal")
			return
		}
		if previous != nil {
			if !bytes.Equal(previous.fingerprint, key.fingerprint[:]) {
				writeError(w, http.StatusConflict, "idempotency_conflict")
				return
			}
			writeReceipt(w, previous.status, previous.body)
			return
		}
	}

	change, accepted := calculate(p.profile)
	status, payload := http.StatusOK, change.payload
	if !accepted {
		status, payload = http.StatusConflict, map[string]string{"error": "insufficient_seals"}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	body = append(body, '\n')
	if s.db != nil && (accepted || key.value != "") {
		if err := s.saveGame(r.Context(), p.id, action, change, accepted, key, status, body); err != nil {
			writeError(w, http.StatusInternalServerError, "internal")
			return
		}
	}
	if accepted {
		p.profile = change.profile
	}
	writeReceipt(w, status, body)
}
