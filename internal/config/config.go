package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DefaultCheckpoint string            `json:"defaultCheckpoint"`
	StackDepth        int               `json:"stackDepth"`
	TimeWindowMinutes int               `json:"timeWindowMinutes"`
	LearningEnabled   bool              `json:"learningEnabled"`
	CreateMissingDirs bool              `json:"createMissingDirs"`
	AutoLS            bool              `json:"autoLS"`
	BackJumpMode      string            `json:"backJumpMode"` // "stack", "toggle", "off"
	Interactive       bool              `json:"interactive"`
	ClearBeforeLS     bool              `json:"clearBeforeLS"`
	FileAssociations  map[string]string `json:"fileAssociations"` // map[".ext"]"AppName"
	SearchPaths       []string          `json:"searchPaths"`
	SelectorMode      string            `json:"selector_mode"`
	AmbiguityThreshold int              `json:"ambiguity_threshold"`
}

func NewDefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		DefaultCheckpoint: "",
		StackDepth:        50,
		TimeWindowMinutes: 2,
		LearningEnabled:   true,
		CreateMissingDirs: false,
		AutoLS:            true,
		BackJumpMode:      "stack",
		Interactive:       false,
		ClearBeforeLS:     false,
		FileAssociations: map[string]string{
			".go":  "Antigravity",
			".md":  "Antigravity",
			".txt": "TextEdit",
			"*":    "Antigravity", // General default
		},
		SearchPaths: []string{filepath.Join(home, "Developer")}, // sensible default
		SelectorMode:       "always",
		AmbiguityThreshold: 200,
	}
}

func GetConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "oi", "config.json")
}

func Load() (*Config, error) {
	path := GetConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewDefaultConfig(), nil
		}
		return nil, err
	}

	cfg := NewDefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Save() error {
	path := GetConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
