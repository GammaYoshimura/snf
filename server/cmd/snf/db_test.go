package main

import (
	"path/filepath"
	"testing"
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
