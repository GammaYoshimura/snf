package main

import (
	"fmt"
	"os"
	"path/filepath"
)

type config struct {
	addr   string
	dbPath string
}

func readConfig(env func(string) string) (config, error) {
	cfg := config{addr: env("SNF_ADDR"), dbPath: env("SNF_DB")}
	if cfg.addr == "" {
		cfg.addr = address
	}
	if cfg.dbPath == "" {
		cfg.dbPath = "game.db"
	}
	info, err := os.Stat(filepath.Dir(cfg.dbPath))
	if err != nil {
		return cfg, fmt.Errorf("SNF_DB: %w", err)
	}
	if !info.IsDir() {
		return cfg, fmt.Errorf("SNF_DB: parent is not a directory")
	}
	if info, err := os.Stat(cfg.dbPath); err == nil && !info.Mode().IsRegular() {
		return cfg, fmt.Errorf("SNF_DB: path is not a regular file")
	} else if err != nil && !os.IsNotExist(err) {
		return cfg, fmt.Errorf("SNF_DB: %w", err)
	}
	return cfg, nil
}
