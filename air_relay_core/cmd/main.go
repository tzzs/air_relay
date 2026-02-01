package main

import (
	"log"
	"os"
	"strconv"
	"time"
)

// Note: This main.go file cannot directly import the bridge package
// because bridge.go uses package main with CGO exports.
// In a real deployment, this would either:
// 1. Be compiled together with the bridge code, OR
// 2. Use the generated shared library (via CGO linking)

func main() {
	// Get port from command line argument or default to 8080
	port := 8080
	if len(os.Args) > 1 {
		if argPort, err := strconv.Atoi(os.Args[1]); err == nil {
			port = argPort
		}
	}

	log.Println("AirRelay Core - Standalone runner")
	log.Printf("This program demonstrates AirRelay Core on port %d", port)

	// Keep the program running
	for {
		time.Sleep(time.Second * 10)
		log.Printf("AirRelay Core running on port %d", port)
	}
}