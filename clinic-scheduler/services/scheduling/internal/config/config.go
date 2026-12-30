// Package config reads the scheduling configuration from environment variables once, at
// startup.
package config

import (
	"cmp"
	"errors"
	"os"
)

// Config is the scheduling configuration.
type Config struct {
	// Addr is the TCP address the API listens on (HTTP_ADDR, default ":8080").
	Addr string
	// ProbeAddr is the TCP address of the liveness and readiness probes (PROBE_ADDR,
	// default ":8081").
	ProbeAddr string
	// DatabaseURL is the Postgres connection string, password included (DATABASE_URL,
	// required). The standard PG* variables add what it leaves out, such as PGSSLMODE.
	DatabaseURL string
}

// Load returns the configuration from the environment.
func Load() (Config, error) {
	cfg := Config{
		Addr:        cmp.Or(os.Getenv("HTTP_ADDR"), ":8080"),
		ProbeAddr:   cmp.Or(os.Getenv("PROBE_ADDR"), ":8081"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}

	return cfg, nil
}
