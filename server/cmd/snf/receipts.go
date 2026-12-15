package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

type receiptKey struct {
	value       string
	fingerprint [32]byte
}

type receipt struct {
	fingerprint []byte
	status      int
	body        []byte
}

func actionKey(r *http.Request, action string) (receiptKey, bool) {
	key := r.Header.Get("Idempotency-Key")
	if len(key) > 128 || strings.ContainsAny(key, " \t,") {
		return receiptKey{}, false
	}
	// Each valid action has exactly one canonical payload: its route or light purchase.
	return receiptKey{key, sha256.Sum256([]byte(action))}, true
}

func (s *sessions) readReceipt(ctx context.Context, id int64, key receiptKey) (*receipt, error) {
	var previous receipt
	err := s.db.QueryRowContext(ctx, "SELECT fingerprint, status, body FROM receipts WHERE profile_id=? AND key=?", id, key.value).
		Scan(&previous.fingerprint, &previous.status, &previous.body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &previous, nil
}

func writeReceipt(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
