package phps

import (
	"encoding/json"
	"errors"
	"os"
)

// Config maps to ~/.config/phps/config.json.
// Stored as JSON for zero-dep simplicity (PRD §6.8 shows TOML; format is internal).
type Config struct {
	General struct {
		AutoRefresh     bool `json:"auto_refresh"`
		CacheTTLSeconds int  `json:"cache_ttl_seconds"`
	} `json:"general"`
	Switch struct {
		RestartFPM bool `json:"restart_fpm"`
	} `json:"switch"`
	Manual  []ManualSource    `json:"manual,omitempty"`
	Aliases map[string]string `json:"aliases,omitempty"`
	Ignore  []string          `json:"ignore,omitempty"`
}

type ManualSource struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func DefaultConfig() *Config {
	c := &Config{}
	c.General.CacheTTLSeconds = 3600
	return c
}

func LoadConfig(p *Paths) (*Config, error) {
	b, err := os.ReadFile(p.ConfigFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultConfig(), nil
		}
		return nil, err
	}
	c := DefaultConfig()
	if err := json.Unmarshal(b, c); err != nil {
		return nil, err
	}
	return c, nil
}

func SaveConfig(p *Paths, c *Config) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(p.ConfigFile, b, 0o644)
}
