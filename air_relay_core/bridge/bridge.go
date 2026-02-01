package main

/*
#include <stdlib.h>
typedef void (*OnEventCallback)(int eventType, const char* data);

// Global callback function pointer
static OnEventCallback g_callback = NULL;

// Set the callback function
static void set_callback(OnEventCallback cb) {
    g_callback = cb;
}

// Call the callback if it's set
static void call_callback(int event_type, const char* data) {
    if (g_callback != NULL) {
        g_callback(event_type, data);
    }
}

// Helper to create a copy of a string for safe use in callback
static char* copy_string(const char* str) {
    if (str == NULL) return NULL;
    size_t len = strlen(str);
    char* copy = malloc(len + 1);
    if (copy != NULL) {
        strcpy(copy, str);
    }
    return copy;
}
*/
import "C"
import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"unsafe"

	"air_relay_core/pkg/discovery"
)

// Global discovery service instance
var globalDiscovery *discovery.Service
var mu sync.Mutex // Mutex to protect access to globalDiscovery

// Event types for callback
const (
	EventDeviceFound = iota
	EventDeviceLost
	EventError
)

//export InitCore
func InitCore(configJSON *C.char) C.int {
	mu.Lock()
	defer mu.Unlock()

	configStr := C.GoString(configJSON)

	// Here we would typically parse the config JSON and initialize logging
	// For now, we'll just log to console
	log.SetOutput(os.Stdout)
	log.Printf("Initializing AirRelay Core with config: %s", configStr)

	return 0 // Success
}

//export StartDiscovery
func StartDiscovery(serviceTag *C.char) {
	mu.Lock()
	defer mu.Unlock()

	tag := C.GoString(serviceTag)
	log.Printf("Starting discovery with tag: %s", tag)

	// Use a default port if none specified
	port := 8080

	// Initialize discovery service
	globalDiscovery = discovery.NewService(port)

	// Set up callbacks
	globalDiscovery.SetCallbacks(
		func(device *discovery.Device) {
			// Callback when device is found
			deviceData, err := json.Marshal(device)
			if err != nil {
				log.Printf("Error marshaling device data: %v", err)
				return
			}

			// Convert to C string and ensure it's safe to pass to C
			dataStr := string(deviceData)
			cData := C.CString(dataStr)
			if cData != nil {
				// Use a goroutine to prevent blocking the discovery process
				go func() {
					C.call_callback(EventDeviceFound, cData)
					C.free(unsafe.Pointer(cData)) // Free the C string after use
				}()
			}
		},
		func(deviceID string) {
			// Callback when device is lost
			lostData := fmt.Sprintf(`{"deviceID": "%s"}`, deviceID)

			cData := C.CString(lostData)
			if cData != nil {
				// Use a goroutine to prevent blocking the discovery process
				go func() {
					C.call_callback(EventDeviceLost, cData)
					C.free(unsafe.Pointer(cData)) // Free the C string after use
				}()
			}
		},
	)

	// Start broadcasting our presence
	err := globalDiscovery.StartBroadcast()
	if err != nil {
		log.Printf("Failed to start broadcast: %v", err)

		// Send error callback
		errorMsg := fmt.Sprintf(`{"error": "%v"}`, err)
		cData := C.CString(errorMsg)
		if cData != nil {
			go func() {
				C.call_callback(EventError, cData)
				C.free(unsafe.Pointer(cData)) // Free the C string after use
			}()
		}
		return
	}

	// Start listening for other devices
	go func() {
		err := globalDiscovery.StartListener(nil) // Use background context
		if err != nil {
			log.Printf("Failed to start listener: %v", err)

			// Send error callback
			errorMsg := fmt.Sprintf(`{"error": "%v"}`, err)
			cData := C.CString(errorMsg)
			if cData != nil {
				go func() {
					C.call_callback(EventError, cData)
					C.free(unsafe.Pointer(cData)) // Free the C string after use
				}()
			}
		}
	}()
}

//export ShareFile
func ShareFile(filePath *C.char) *C.char {
	mu.Lock()
	defer mu.Unlock()

	filePathStr := C.GoString(filePath)
	log.Printf("Registering file for sharing: %s", filePathStr)

	// In a real implementation, this would register the file and return a unique ID
	// For now, we'll just return a placeholder
	fileID := fmt.Sprintf("file_%s", filePathStr)

	return C.CString(fileID)
}

//export DownloadFile
func DownloadFile(peerIP *C.char, fileID *C.char, savePath *C.char) {
	mu.Lock()
	defer mu.Unlock()

	peerIPStr := C.GoString(peerIP)
	fileIDStr := C.GoString(fileID)
	savePathStr := C.GoString(savePath)

	log.Printf("Starting download: file %s from %s to %s", fileIDStr, peerIPStr, savePathStr)

	// In a real implementation, this would start the QUIC-based download
	// For now, we'll just log the intent
}

//export GetDevices
func GetDevices() *C.char {
	mu.Lock()
	defer mu.Unlock()

	if globalDiscovery == nil {
		result := `[]`
		return C.CString(result)
	}

	devices := globalDiscovery.GetDevices()

	deviceList := make([]map[string]interface{}, len(devices))
	for i, d := range devices {
		deviceList[i] = map[string]interface{}{
			"name":     d.Name,
			"addr":     d.Addr,
			"port":     d.Port,
			"info":     d.Info,
			"lastSeen": d.LastSeen.Unix(),
			"isOnline": d.IsOnline,
		}
	}

	result, err := json.Marshal(deviceList)
	if err != nil {
		log.Printf("Error marshaling device list: %v", err)
		return C.CString("[]")
	}

	return C.CString(string(result))
}

//export SetCallbackFunction
func SetCallbackFunction(callback unsafe.Pointer) {
	// This function is called from the C side to set the callback function
	C.set_callback((*[0]byte)(callback))
}

func main() {
	// This is required for CGO to work but typically will be empty
}