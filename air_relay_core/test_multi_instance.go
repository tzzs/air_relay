// Simple test program to demonstrate multi-instance discovery
package main

import (
	"fmt"
	"log"
	"time"

	"air_relay_core/bridge"
)

func main() {
	fmt.Println("Starting AirRelay Multi-Instance Discovery Test...")

	// Initialize core
	config := `{"log_level": "info", "port": 8080, "storage_dir": "./test_storage"}`
	result := bridge.InitCore(config)
	if result != 0 {
		log.Fatalf("Failed to initialize core: %d", result)
	}

	fmt.Println("Core initialized successfully")

	// Start discovery
	bridge.StartDiscovery("_airrelay_test._tcp")
	fmt.Println("Discovery started, waiting for devices...")

	// Wait and periodically check for devices
	for i := 0; i < 30; i++ { // Check for 5 minutes total
		// Sleep for 10 seconds
		time.Sleep(10 * time.Second)

		// Get devices
		devicesJSON := bridge.GetDevices()
		fmt.Printf("Iteration %d: Current devices: %s\n", i+1, devicesJSON)
	}

	fmt.Println("Test completed")
}