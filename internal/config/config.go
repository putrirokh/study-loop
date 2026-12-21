// Package config loads application configuration from the environment
// with development-friendly defaults (see ADR-0005).
package config

import "os"

type Config struct {
	Port         string // HTTP listen port
	JwtSecret    string // HS256 signing key for session tokens
	DBDriver     string // "file" (bbolt) or "postgres"
	DatabaseURL  string // postgres DSN, used when DBDriver=postgres
	FileDBPath   string // bbolt file path, used when DBDriver=file
	CookieDomain string // session cookie domain
	CookieSecure bool   // set Secure on the session cookie (TLS only)
}

// Defaults returns the development configuration, equal to the values
// the app used before configuration existed.
func Defaults() *Config {
	return &Config{
		Port:         "8080",
		JwtSecret:    "secret-key",
		DBDriver:     "file",
		FileDBPath:   "file.db",
		CookieDomain: "localhost",
		CookieSecure: false,
	}
}

// Load reads configuration from environment variables over Defaults.
func Load() *Config {
	cfg := Defaults()

	if v := os.Getenv("PORT"); v != "" {
		cfg.Port = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JwtSecret = v
	}
	if v := os.Getenv("DB_DRIVER"); v != "" {
		cfg.DBDriver = v
	}
	if v := os.Getenv("DATABASE_URL"); v != "" {
		cfg.DatabaseURL = v
	}
	if v := os.Getenv("FILE_DB_PATH"); v != "" {
		cfg.FileDBPath = v
	}
	if v := os.Getenv("COOKIE_DOMAIN"); v != "" {
		cfg.CookieDomain = v
	}
	if os.Getenv("COOKIE_SECURE") == "true" {
		cfg.CookieSecure = true
	}

	return cfg
}
