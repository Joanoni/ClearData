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

// AnthropicAPIKey returns the Anthropic API key from the environment.
// Set CLEARDATA_ANTHROPIC_API_KEY in the .env file or environment.
func AnthropicAPIKey() string {
	return os.Getenv("CLEARDATA_ANTHROPIC_API_KEY")
}

// FrontendDistPath returns the path to the compiled frontend assets.
// Defaults to ./src/frontend/dist if the env var is not set.
func FrontendDistPath() string {
	p := os.Getenv("CLEARDATA_FRONTEND_DIST")
	if p == "" {
		p = "./src/frontend/dist"
	}
	return p
}
