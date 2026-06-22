// Package config loads PMM MCP server settings from environment variables.
// Mirrors the Python pydantic Settings (env prefix PMM_).
package config

import (
	"os"
	"strconv"
)

type Config struct {
	// PMM connection
	URL              string
	APIToken         string
	VerifyTLS        bool
	TimeoutSeconds   int
	DefaultTimeRange string

	// MCP server transport
	Transport string // "stdio" | "http"
	Host      string
	Port      int

	// Client-facing auth token (required when Transport == "http").
	// Clients must send: Authorization: Bearer <MCPAuthToken>
	MCPAuthToken string
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

func envInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// Load reads configuration from the environment.
func Load() *Config {
	return &Config{
		URL:              env("PMM_URL", ""),
		APIToken:         env("PMM_API_TOKEN", ""),
		VerifyTLS:        envBool("PMM_VERIFY_TLS", true),
		TimeoutSeconds:   envInt("PMM_TIMEOUT_SECONDS", 30),
		DefaultTimeRange: env("PMM_DEFAULT_TIME_RANGE", "1h"),
		Transport:        env("PMM_TRANSPORT", "stdio"),
		Host:             env("PMM_HOST", "0.0.0.0"),
		Port:             envInt("PMM_PORT", 9000),
		MCPAuthToken:     env("PMM_MCP_AUTH_TOKEN", ""),
	}
}
