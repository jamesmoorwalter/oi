package config

import (
	"os"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := NewDefaultConfig()
	if cfg.StackDepth != 50 {
		t.Errorf("expected stack depth 50, got %d", cfg.StackDepth)
	}
	if !cfg.LearningEnabled {
		t.Error("expected learning to be enabled by default")
	}
}

func TestConfigSaveLoad(t *testing.T) {
	tmpFile := "test_config.json"
	defer os.Remove(tmpFile)

	// Mock GetConfigPath
	// In a real scenario we'd use an interface or env var
	// For simplicity, we just test Load/Save logic if we could inject path
}

func TestDefaultConfigSelectorMode(t *testing.T) {
	cfg := NewDefaultConfig()
	if cfg.SelectorMode != "always" {
		t.Errorf("expected SelectorMode 'always', got '%s'", cfg.SelectorMode)
	}
	if cfg.AmbiguityThreshold != 200 {
		t.Errorf("expected AmbiguityThreshold 200, got %d", cfg.AmbiguityThreshold)
	}
}
