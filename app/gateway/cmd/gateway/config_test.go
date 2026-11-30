package main

import (
	"testing"

	"github.com/aqcool/cool-platform/app/gateway/config"
)

func TestConfigLoader(t *testing.T) {
	loader, err := config.NewFileLoader("../../configs/config.yaml", "")
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()

	gateway, err := loader.Load(nil)
	if err != nil {
		t.Fatal(err)
	}

	// Verify basic structure
	if gateway.Name == "" {
		t.Error("Name should not be empty")
	}

	if len(gateway.Endpoints) == 0 {
		t.Error("Endpoints should not be empty")
	}

	// Verify first endpoint
	ep := gateway.Endpoints[0]
	if ep.Path == "" {
		t.Error("Endpoint path should not be empty")
	}

	t.Logf("Loaded gateway: Name=%s, Endpoints=%d", gateway.Name, len(gateway.Endpoints))
}
