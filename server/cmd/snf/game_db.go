package main

import (
	"context"
	"time"
)

func (s *sessions) saveGame(ctx context.Context, playerID int64, action string, change gameChange, accepted bool, key receiptKey, status int, body []byte) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if accepted {
		state := change.profile
		if _, err := tx.ExecContext(ctx, "UPDATE profiles SET sellos=?, light=?, revision=? WHERE id=?", state.Sellos, state.Light, state.Revision, playerID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO game_actions VALUES(?, ?, ?, ?, ?)", playerID, state.Revision, action, change.at.UTC().Format(time.RFC3339Nano), body); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO seal_movements VALUES(?, ?, ?)", playerID, state.Revision, change.delta); err != nil {
			return err
		}
	}
	if key.value != "" {
		if _, err := tx.ExecContext(ctx, "INSERT INTO receipts VALUES(?, ?, ?, ?, ?)", playerID, key.value, key.fingerprint[:], status, body); err != nil {
			return err
		}
	}
	return tx.Commit()
}
