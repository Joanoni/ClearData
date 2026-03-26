package config

import "os"

// JWTSecret returns the HS256 signing key for JWT tokens.
// It reads CLEARDATA_JWT_SECRET from the environment; if unset it falls back
// to a development-only default. Override this env var in production.
func JWTSecret() []byte {
	s := os.Getenv("CLEARDATA_JWT_SECRET")
	if s == "" {
		s = "cleardata-secret-key-change-in-production"
	}
	return []byte(s)
}
