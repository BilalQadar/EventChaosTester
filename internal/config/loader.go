package config

import (
	"encoding/json"
	"fmt"
	"os"
)

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func validate(cfg *Config) error {
	if cfg.Name == "" {
		return fmt.Errorf("config name is required")
	}

	if cfg.Topic == "" {
		return fmt.Errorf("topic is required")
	}

	if len(cfg.Fixtures) == 0 {
		return fmt.Errorf("at least one fixture is required")
	}

	if cfg.Key.Name == "" {
		return fmt.Errorf("key.name is required")
	}

	if len(cfg.Payload) == 0 {
		return fmt.Errorf("payload must have at least one field")
	}

	// Validate emit
	if cfg.Emit.Mode != "immediate" && cfg.Emit.Mode != "interval" {
		return fmt.Errorf("emit.mode must be 'immediate' or 'interval'")
	}

	if cfg.Emit.Mode == "interval" && cfg.Emit.WaitMs <= 0 {
		return fmt.Errorf("emit.waitMs must be > 0 for interval mode")
	}

	return nil
}

