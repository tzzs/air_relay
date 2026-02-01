package main

import (
	"log"
	"time"
)

func main() {
	// Initialize the core with basic config
	config := `{"log_level": "info", "port": 8080}`
	result := InitCore(C.CString(config))

	if result != 0 {
		log.Printf("Failed to initialize core: %d", result)
		return
	}

	log.Println("AirRelay Core initialized successfully")

	// Start device discovery
	StartDiscovery(C.CString("_airrelay._tcp"))
	log.Println("Device discovery started")

	// Keep the program running
	for {
		time.Sleep(time.Second * 10)

		// Get and print current devices
		devicesJSON := GetDevices()
		log.Printf("Current devices: %s", C.GoString(devicesJSON))
	}
}