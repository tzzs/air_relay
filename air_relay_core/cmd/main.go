package main

import (
	"log"
	"os"
	"strconv"
	"time"
)

func main() {
	// Get port from command line argument or default to 8080
	port := 8080
	if len(os.Args) > 1 {
		if argPort, err := strconv.Atoi(os.Args[1]); err == nil {
			port = argPort
		}
	}

	// Initialize the core with basic config
	config := `{"log_level": "info", "port": ` + strconv.Itoa(port) + `, "storage_dir": "./storage"}`
	result := InitCore(C.CString(config))

	if result != 0 {
		log.Printf("Failed to initialize core: %d", result)
		return
	}

	log.Println("AirRelay Core initialized successfully")

	// Start device discovery
	serviceTag := "_airrelay_" + strconv.Itoa(port) + "._tcp" // Different service tag per port
	StartDiscovery(C.CString(serviceTag))
	log.Printf("Device discovery started on port %d with service %s", port, serviceTag)

	// Keep the program running
	for {
		time.Sleep(time.Second * 10)

		// Get and print current devices
		devicesJSON := GetDevices()
		log.Printf("Current devices on port %d: %s", port, C.GoString(devicesJSON))
	}
}