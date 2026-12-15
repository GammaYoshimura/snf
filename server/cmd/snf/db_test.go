package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMigrationPreservesProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test space.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO profiles(sellos) VALUES(3)"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var balance int
	if err := db.QueryRow("SELECT sellos FROM profiles").Scan(&balance); err != nil || balance != 3 {
		t.Fatalf("balance %d: %v", balance, err)
	}
}

func TestSQLiteSettingsAndBoundedWriter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock.db")
	first, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	var mode string
	if err := first.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("mode %q: %v", mode, err)
	}
	if _, err := first.Exec("INSERT INTO sessions VALUES(zeroblob(32), 999)"); err == nil {
		t.Fatal("missing foreign key rejection")
	}
	tx, err := first.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("INSERT INTO profiles DEFAULT VALUES"); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if _, err := second.Exec("INSERT INTO profiles DEFAULT VALUES"); err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("unexpected contention: %v, %v", err, time.Since(start))
	}
}

func TestGuestSessionPersistsOnlyDigest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	first := request(routesWithDB(db), "POST", "/api/v1/guests", nil)
	token := first.Result().Cookies()[0]
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions WHERE token_hash = ?", []byte(token.Value)).Scan(&count); err != nil || count != 0 {
		t.Fatalf("literal token stored: %d %v", count, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if me := request(routesWithDB(db), "GET", "/api/v1/me", token); me.Code != 200 {
		t.Fatalf("session lost: %d", me.Code)
	}
}

func TestGamePersistsAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "game.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	handler := routesWithDB(db)
	guest := request(handler, "POST", "/api/v1/guests", nil)
	cookie := guest.Result().Cookies()[0]
	trip := mutate(handler, "/api/v1/trips", cookie, `{"route":"farol"}`, "")
	upgrade := mutate(handler, "/api/v1/upgrades", cookie, "", "")
	if trip.Code != 200 || upgrade.Code != 200 {
		t.Fatalf("%d: %s / %d: %s", trip.Code, trip.Body, upgrade.Code, upgrade.Body)
	}
	db.Close()
	db, err = openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	me := request(routesWithDB(db), "GET", "/api/v1/me", cookie)
	if me.Body.String() != upgrade.Body.String() {
		t.Fatalf("profile lost: %s", me.Body)
	}
	var actions, delta, revision int
	if err := db.QueryRow("SELECT COUNT(*), SUM(delta), MAX(revision) FROM seal_movements").Scan(&actions, &delta, &revision); err != nil {
		t.Fatal(err)
	}
	var state profile
	if err := json.Unmarshal(me.Body.Bytes(), &state); err != nil || actions != 2 || delta != state.Sellos || revision != 2 || state.Light != 1 {
		t.Fatalf("ledger mismatch: actions=%d delta=%d revision=%d state=%+v err=%v", actions, delta, revision, state, err)
	}
}

func mutate(handler http.Handler, path string, cookie *http.Cookie, body, key string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	r.AddCookie(cookie)
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func TestReceiptReplaysOnceAfterRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "retry.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	handler := routesWithDB(db)
	guest := request(handler, "POST", "/api/v1/guests", nil)
	cookie := guest.Result().Cookies()[0]
	replies := make(chan *httptest.ResponseRecorder, 2)
	for i := 0; i < 2; i++ {
		go func() { replies <- mutate(handler, "/api/v1/trips", cookie, `{"route":"farol"}`, "same") }()
	}
	one, two := <-replies, <-replies
	if one.Code != 200 || two.Code != 200 || one.Body.String() != two.Body.String() {
		t.Fatal("different receipts")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	replay := mutate(routesWithDB(db), "/api/v1/trips", cookie, `{"route":"farol"}`, "same")
	if replay.Code != 200 || replay.Body.String() != one.Body.String() {
		t.Fatal("receipt lost after restart")
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM seal_movements").Scan(&count); err != nil || count != 1 {
		t.Fatalf("duplicate abono: %d %v", count, err)
	}
}

func TestReceiptRejectsDifferentIntent(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "conflict.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := routesWithDB(db)
	guest := request(h, "POST", "/api/v1/guests", nil)
	cookie := guest.Result().Cookies()[0]
	first := mutate(h, "/api/v1/trips", cookie, `{"route":"farol"}`, "key")
	if first.Code != 200 {
		t.Fatalf("first: %d", first.Code)
	}
	before := request(h, "GET", "/api/v1/me", cookie).Body.String()
	other := mutate(h, "/api/v1/trips", cookie, `{"route":"boya"}`, "key")
	after := request(h, "GET", "/api/v1/me", cookie).Body.String()
	if other.Code != 409 || !strings.Contains(other.Body.String(), "idempotency_conflict") || before != after {
		t.Fatalf("conflict: %d %s", other.Code, other.Body)
	}
}

func TestReceiptFailureRollsBackEntireTrip(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "atomic.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := routesWithDB(db)
	guest := request(h, "POST", "/api/v1/guests", nil)
	cookie := guest.Result().Cookies()[0]
	if _, err := db.Exec(`CREATE TRIGGER reject_receipt BEFORE INSERT ON receipts
        BEGIN SELECT RAISE(ABORT, 'test failure'); END`); err != nil {
		t.Fatal(err)
	}
	failed := mutate(h, "/api/v1/trips", cookie, `{"route":"farol"}`, "atomic")
	me := request(h, "GET", "/api/v1/me", cookie)
	var games, movements, receipts, revision int
	err = db.QueryRow(`SELECT (SELECT COUNT(*) FROM game_actions), (SELECT COUNT(*) FROM seal_movements),
        (SELECT COUNT(*) FROM receipts), (SELECT revision FROM profiles)`).Scan(&games, &movements, &receipts, &revision)
	if failed.Code != 500 || me.Body.String() != guest.Body.String() || err != nil || games+movements+receipts+revision != 0 {
		t.Fatalf("rollback: status=%d games=%d movements=%d receipts=%d revision=%d err=%v", failed.Code, games, movements, receipts, revision, err)
	}
	if _, err := db.Exec("DROP TRIGGER reject_receipt"); err != nil {
		t.Fatal(err)
	}
	if retried := mutate(h, "/api/v1/trips", cookie, `{"route":"farol"}`, "atomic"); retried.Code != 200 {
		t.Fatalf("retry after rollback: %d", retried.Code)
	}
}

func TestFreshAndPopulatedMigrationAgree(t *testing.T) {
	populatedPath := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", populatedPath)
	if err != nil {
		t.Fatal(err)
	}
	script, err := migrations.ReadFile("migrations/001_profiles.sql")
	if err != nil {
		t.Fatal(err)
	}
	ledgerSchema, err := migrations.ReadFile("migrations/002_game_actions.sql")
	if err != nil {
		t.Fatal(err)
	}
	seed := `PRAGMA user_version=2;
        INSERT INTO profiles(sellos, revision) VALUES(3, 1), (1, 1);
        INSERT INTO game_actions VALUES
            (1, 1, 'farol', '2026-12-15T12:00:00Z', '{}'),
            (2, 1, 'boya', '2026-12-15T12:00:00Z', '{}');
        INSERT INTO seal_movements VALUES (1, 1, 3), (2, 1, 1);`
	if _, err := old.Exec(string(script) + string(ledgerSchema) + seed); err != nil {
		t.Fatal(err)
	}
	token := sha256.Sum256([]byte("previous-session"))
	if _, err := old.Exec("INSERT INTO sessions VALUES(?, 1)", token[:]); err != nil {
		t.Fatal(err)
	}
	var oldMovements int
	if err := old.QueryRow("SELECT SUM(delta) FROM seal_movements").Scan(&oldMovements); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	for _, sample := range []struct {
		path                                   string
		profiles, balance, sessions, movements int
	}{
		{filepath.Join(t.TempDir(), "fresh.db"), 0, 0, 0, 0},
		{populatedPath, 2, 4, 1, oldMovements},
	} {
		db, err := openDB(sample.path)
		if err != nil {
			t.Fatal(err)
		}
		var version, count, sum, sessions, movements int
		if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(sellos),0), (SELECT COUNT(*) FROM sessions) FROM profiles").Scan(&count, &sum, &sessions); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow("SELECT COALESCE(SUM(delta),0) FROM seal_movements").Scan(&movements); err != nil {
			t.Fatal(err)
		}
		if version != 3 || count != sample.profiles || sum != sample.balance || sessions != sample.sessions || movements != sample.movements {
			t.Errorf("%s: expected schema 3 and preserved data, got %d/%d/%d/%d/%d", sample.path, version, count, sum, sessions, movements)
		}
		if _, err := db.Exec("INSERT INTO profiles DEFAULT VALUES"); err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
