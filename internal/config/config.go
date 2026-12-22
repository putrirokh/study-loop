// Package config loads application configuration from the environment
// with development-friendly defaults (see ADR-0005).
package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port                 string // HTTP listen port
	JwtSecret            string // HS256 signing key for session tokens
	DBDriver             string // "file" (bbolt) or "postgres"
	DatabaseURL          string // postgres DSN, used when DBDriver=postgres
	FileDBPath           string // bbolt file path, used when DBDriver=file
	CookieSecure         bool   // set Secure on the session cookie (TLS only)
	RemindersEnabled     bool   // run the deadline reminder worker
	ReminderIntervalSecs int    // seconds between reminder scans
	SMTPAddr             string // host:port for reminder emails (MailHog in dev)
	SMTPFrom             string // From address for reminder emails
}

// Defaults returns the development configuration, equal to the values
// the app used before configuration existed.
func Defaults() *Config {
	return &Config{
		Port:                 "8080",
		JwtSecret:            "secret-key",
		DBDriver:             "file",
		FileDBPath:           "file.db",
		CookieSecure:         false,
		RemindersEnabled:     false,
		ReminderIntervalSecs: 60,
		SMTPAddr:             "localhost:1025",
		SMTPFrom:             "studyloop@localhost",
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
	if os.Getenv("COOKIE_SECURE") == "true" {
		cfg.CookieSecure = true
	}
	if os.Getenv("REMINDERS_ENABLED") == "true" {
		cfg.RemindersEnabled = true
	}
	if v := os.Getenv("REMINDER_INTERVAL_SECS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.ReminderIntervalSecs = n
		}
	}
	if v := os.Getenv("SMTP_ADDR"); v != "" {
		cfg.SMTPAddr = v
	}
	if v := os.Getenv("SMTP_FROM"); v != "" {
		cfg.SMTPFrom = v
	}

	return cfg
}
