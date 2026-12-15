package main

import (
	"path/filepath"
	"testing"
)

func TestConfig(t *testing.T) {
	cfg, err := readConfig(func(string) string { return "" })
	if err != nil || cfg.addr != "127.0.0.1:8080" || cfg.dbPath != "game.db" {
		t.Fatalf("defaults: %+v %v", cfg, err)
	}
	values := map[string]string{"SNF_ADDR": "127.0.0.1:8081", "SNF_DB": filepath.Join(t.TempDir(), "missing", "game.db")}
	cfg, err = readConfig(func(key string) string { return values[key] })
	if err == nil || cfg.addr != values["SNF_ADDR"] {
		t.Fatalf("invalid path accepted: %+v %v", cfg, err)
	}
}
