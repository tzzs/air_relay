package main

import (
	"testing"
)

func TestDiscoveryInitialization(t *testing.T) {
	// This test verifies that the discovery service can be initialized
	config := `{"log_level": "info", "port": 8080}`
	result := InitCore(C.CString(config))

	if result != 0 {
		t.Errorf("Expected InitCore to return 0, got %d", result)
	}
}