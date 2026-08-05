// Package config handles on-disk persistence: user config (rarely changes,
// hand-editable) kept separate from runtime state (changes every tick).
// Splitting them means a user can safely delete state.json to reset today's
// counters without losing their chosen interval/waking hours.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/vigneshakaviki/waterline/internal/reminder"
)

func dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	d := filepath.Join(base, "waterline")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return "", err
	}
	return d, nil
}

func configPath() (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

func statePath() (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "state.json"), nil
}

func LoadConfig() reminder.Config {
	cfg := reminder.DefaultConfig()
	path, err := configPath()
	if err != nil {
		return cfg
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg) // corrupt/partial file: fall back to defaults already in cfg
	return cfg
}

func SaveConfig(cfg reminder.Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func LoadState(cfg reminder.Config, fallback reminder.State) reminder.State {
	path, err := statePath()
	if err != nil {
		return fallback
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fallback
	}
	var s reminder.State
	if err := json.Unmarshal(data, &s); err != nil {
		return fallback
	}
	return s
}

func SaveState(s reminder.State) error {
	path, err := statePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
