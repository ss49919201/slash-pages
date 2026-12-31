// Package config reads the settings from environment variables.
package config

import (
	"errors"
	"os"
)

const defaultAddr = "127.0.0.1:8080"

type Config struct {
	Addr     string
	MySQLDSN string
}

func Load() (Config, error) {
	cfg := Config{
		Addr:     os.Getenv("ADDR"),
		MySQLDSN: os.Getenv("MYSQL_DSN"),
	}
	if cfg.Addr == "" {
		cfg.Addr = defaultAddr
	}
	if cfg.MySQLDSN == "" {
		return Config{}, errors.New("MYSQL_DSN is not set")
	}
	return cfg, nil
}
