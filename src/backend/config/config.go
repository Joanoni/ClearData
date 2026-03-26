package config

import (
	"encoding/json"
	"fmt"
	"os"

	"cleardata/models"
)

const defaultConfigPath = "./config.json"

// LoadConfig reads the config.json file from the path specified by the
// CLEARDATA_CONFIG_PATH environment variable (default: ./config.json) and
// returns a fully parsed *models.AppConfig.
func LoadConfig() (*models.AppConfig, error) {
	path := os.Getenv("CLEARDATA_CONFIG_PATH")
	if path == "" {
		path = defaultConfigPath
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: cannot read file %q: %w", path, err)
	}

	var cfg models.AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config: cannot parse JSON from %q: %w", path, err)
	}

	return &cfg, nil
}
