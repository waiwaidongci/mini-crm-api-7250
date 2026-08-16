package config

import (
	"os"
	"time"
)

type Config struct {
	DBURL     string
	HTTPAddr  string
	JWTSecret string
	TokenTTL  time.Duration
	GinMode   string
}

func Load() Config {
	cfg := Config{
		DBURL:     "postgres://postgres:postgres@127.0.0.1:55432/mini_crm?sslmode=disable",
		HTTPAddr:  ":18104",
		JWTSecret: "mini-crm-local-secret",
		TokenTTL:  24 * time.Hour,
		GinMode:   "debug",
	}

	if v := os.Getenv("DB_URL"); v != "" {
		cfg.DBURL = v
	}
	if v := os.Getenv("HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWTSecret = v
	}
	if v := os.Getenv("TOKEN_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.TokenTTL = d
		}
	}
	if v := os.Getenv("GIN_MODE"); v != "" {
		cfg.GinMode = v
	}

	return cfg
}
