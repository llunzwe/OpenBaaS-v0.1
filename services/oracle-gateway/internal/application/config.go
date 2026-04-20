// Package application holds the orchestration and configuration logic for the Oracle Gateway.
package application

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AdapterConfig describes a single adapter instance in configuration.
type AdapterConfig struct {
	ID     string                 `json:"id"`
	Type   string                 `json:"type"`
	Config map[string]interface{} `json:"config"`
}

// Config is the top-level runtime configuration.
type Config struct {
	Adapters []AdapterConfig `json:"adapters"`
}

// LoadConfig reads and parses a JSON configuration file.
// The path is sanitized to prevent directory traversal.
func LoadConfig(path string) (*Config, error) {
	clean := filepath.Clean(path)
	if strings.Contains(clean, "..") {
		return nil, fmt.Errorf("invalid config path: directory traversal detected")
	}
	f, err := os.Open(clean)
	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()
	var cfg Config
	if err := json.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	return &cfg, nil
}
