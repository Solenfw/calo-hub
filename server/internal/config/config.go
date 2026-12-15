// Package config centralizes application configuration and environment-driven
// settings used by the server bootstrap.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config stores the runtime settings the application reads from configuration
// sources such as environment variables or deployment files. The project is
// still in the early stages of wiring these values through the app, so the
// struct is intentionally small and expandable.
type Config struct {
	// DB DSN, port, external API keys, etc.
	DatabaseURL string
	Port        string
	// CookieSecure marks the session cookie Secure (HTTPS only). Defaults to
	// true; set COOKIE_SECURE=false only for plain-HTTP local development.
	CookieSecure bool
	// CORSAllowedOrigins lists origins allowed to call the API directly with
	// cookies (comma-separated CORS_ALLOWED_ORIGINS). Empty by default because
	// the frontend proxies /api on its own origin.
	CORSAllowedOrigins []string
}

// Load reads configuration values and returns a populated Config instance.
func Load() (*Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = os.Getenv("SUPABASE_DATABASE_URL")
	}

	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required but not set.")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	cookieSecure := true
	if raw := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("COOKIE_SECURE must be true or false, got %q", raw)
		}
		cookieSecure = parsed
	}

	var origins []string
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, origin)
		}
	}

	return &Config{
		DatabaseURL:        dbURL,
		Port:               port,
		CookieSecure:       cookieSecure,
		CORSAllowedOrigins: origins,
	}, nil
}
