package main

import (
	"os"
	"strconv"
	"testing"
)

// parsePort mirrors the port-parsing logic in main() for testability.
func parsePort(args []string) int {
	port := 8080
	if len(args) > 1 {
		if argPort, err := strconv.Atoi(args[1]); err == nil {
			port = argPort
		}
	}
	return port
}

func TestDefaultPort(t *testing.T) {
	port := parsePort([]string{"cmd"})
	if port != 8080 {
		t.Errorf("expected default port 8080, got %d", port)
	}
}

func TestCustomPort(t *testing.T) {
	port := parsePort([]string{"cmd", "9090"})
	if port != 9090 {
		t.Errorf("expected port 9090, got %d", port)
	}
}

func TestInvalidPortFallsBackToDefault(t *testing.T) {
	port := parsePort([]string{"cmd", "notanumber"})
	if port != 8080 {
		t.Errorf("expected default port 8080 for invalid input, got %d", port)
	}
}

func TestMainPackageCompiles(t *testing.T) {
	// Smoke test: verify the binary can locate its own executable path.
	if _, err := os.Executable(); err != nil {
		t.Errorf("could not resolve executable: %v", err)
	}
}
