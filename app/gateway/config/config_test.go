package config

import (
	"context"
	"encoding/json"
	"testing"
)

func TestFileLoader(t *testing.T) {
	fl := &FileLoader{
		confPath: "./fixtures/config.yaml",
	}
	cfg, err := fl.Load(context.TODO())
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Verify basic structure
	if cfg.Name == "" {
		t.Error("Name should not be empty")
	}

	if len(cfg.Endpoints) == 0 {
		t.Error("Endpoints should not be empty")
	}

	// Check first endpoint has required fields
	ep := cfg.Endpoints[0]
	if ep.Path == "" {
		t.Error("Endpoint path should not be empty")
	}
	if len(ep.Backends) == 0 {
		t.Error("Endpoint should have backends")
	}

	// Log the config for debugging
	data, _ := json.MarshalIndent(cfg, "", "  ")
	t.Logf("Loaded gateway config:\n%s", string(data[:1000])+"...")
}

func TestFileLoaderInvalidPath(t *testing.T) {
	fl := &FileLoader{
		confPath: "./nonexistent.yaml",
	}
	_, err := fl.Load(context.TODO())
	if err == nil {
		t.Error("Expected error for nonexistent file")
	}
}
