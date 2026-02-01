package main

/*
#include <stdlib.h>
#include <string.h>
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
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
	"unsafe"

	"air_relay_core/pkg/core"
	"air_relay_core/pkg/discovery"
	"air_relay_core/pkg/storage"
	"air_relay_core/pkg/transport"
)

// Global discovery service instance
var globalDiscovery *discovery.Service
var globalStorage *storage.FileManager
var globalTransport *transport.ConnectionManager
var mu sync.Mutex // Mutex to protect access to globalDiscovery, globalStorage and globalTransport

// Event types for callback
const (
	EventDeviceFound = iota
	EventDeviceLost
	EventError
	EventSuccess
	EventProgress
	EventCanceled
)

type transferHandle struct {
	cancel context.CancelFunc
}

var transferMu sync.Mutex
var transferHandles = make(map[string]transferHandle)

func registerTransfer(id string, cancel context.CancelFunc) {
	transferMu.Lock()
	defer transferMu.Unlock()
	transferHandles[id] = transferHandle{cancel: cancel}
}

func removeTransfer(id string) {
	transferMu.Lock()
	defer transferMu.Unlock()
	delete(transferHandles, id)
}

func cancelTransfer(id string) bool {
	transferMu.Lock()
	handle, ok := transferHandles[id]
	if ok {
		delete(transferHandles, id)
	}
	transferMu.Unlock()
	if ok && handle.cancel != nil {
		handle.cancel()
	}
	return ok
}

func newTransferID() string {
	return fmt.Sprintf("tx_%d", time.Now().UnixNano())
}

func emitEvent(eventType int, payload map[string]interface{}) {
	if payload == nil {
		payload = map[string]interface{}{}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	cData := C.CString(string(data))
	if cData != nil {
		go func() {
			C.call_callback(C.int(eventType), cData)
			C.free(unsafe.Pointer(cData))
		}()
	}
}

//export InitCore
func InitCore(configJSON *C.char) C.int {
	mu.Lock()
	defer mu.Unlock()

	configStr := C.GoString(configJSON)

	// Parse the config JSON to get storage directory
	var config map[string]interface{}
	if err := json.Unmarshal([]byte(configStr), &config); err != nil {
		log.Printf("Error parsing config JSON: %v", err)
		return -1
	}

	// Get storage directory from config, default to current directory
	storageDir, ok := config["storage_dir"].(string)
	if !ok {
		storageDir = "./storage"
	}

	// Initialize logging
	log.SetOutput(os.Stdout)
	log.Printf("Initializing AirRelay Core with config: %s", configStr)

	// Initialize the storage manager
	var err error
	globalStorage, err = storage.NewFileManager(storageDir)
	if err != nil {
		log.Printf("Error initializing storage manager: %v", err)
		return -1
	}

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

	// Initialize the transport layer with a default configuration
	// In a real implementation, we'd need proper certificates, but for now we'll create a basic config
	// Since we can't easily generate certificates in the current implementation, we'll use a placeholder

	// Start broadcasting our presence
	err := globalDiscovery.StartBroadcast()
	if err != nil {
		log.Printf("Failed to start broadcast: %v", err)

		// Send error callback
		emitEvent(EventError, map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	// Start listening for other devices
	go func() {
		err := globalDiscovery.StartListener(nil) // Use background context
		if err != nil {
			log.Printf("Failed to start listener: %v", err)

			// Send error callback
			emitEvent(EventError, map[string]interface{}{
				"error": err.Error(),
			})
		}
	}()

	// Initialize the transport layer with basic configuration
	// Since proper certificate generation is complex and requires external certificates,
	// in a production system you'd load certificates from secure storage
	// For development/testing purposes, this would need proper certificate handling

	// Note: For QUIC to work properly in a real implementation,
	// you would need to implement proper certificate management
	// This is left as an exercise for production use
}

//export ShareFile
func ShareFile(filePath *C.char) *C.char {
	mu.Lock()
	defer mu.Unlock()

	filePathStr := C.GoString(filePath)
	log.Printf("Registering file for sharing: %s", filePathStr)

	// Check if storage manager is initialized
	if globalStorage == nil {
		log.Printf("Storage manager not initialized")
		return C.CString("")
	}

	// Register the file with the storage manager
	metadata, err := globalStorage.RegisterFile(filePathStr)
	if err != nil {
		log.Printf("Error registering file %s: %v", filePathStr, err)
		return C.CString("")
	}

	// Return the file ID
	return C.CString(metadata.ID)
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
	// We'll use the transport layer to download the file
	if globalTransport == nil {
		log.Printf("Transport layer not initialized. Skipping download.")

		emitEvent(EventError, map[string]interface{}{
			"error":  "transport layer not initialized",
			"fileID": fileIDStr,
			"peerIP": peerIPStr,
		})
		return
	}

	// Construct the remote address
	remoteAddr := fmt.Sprintf("%s:8080", peerIPStr) // Default port for now

	// Perform the download
	ctx, cancel := context.WithCancel(context.Background())
	transferID := newTransferID()
	registerTransfer(transferID, cancel)

	go func() {
		err := globalTransport.DownloadFile(ctx, remoteAddr, fileIDStr, savePathStr, func(done, total uint64) {
			value := 0.0
			if total > 0 {
				value = float64(done) / float64(total)
			}
			emitEvent(EventProgress, map[string]interface{}{
				"type":       "progress",
				"id":         transferID,
				"value":      value,
				"fileID":     fileIDStr,
				"peerIP":     peerIPStr,
				"savePath":   savePathStr,
				"bytesRead":  done,
				"bytesTotal": total,
			})
		})
		removeTransfer(transferID)
		if err != nil {
			if ctx.Err() != nil {
				emitEvent(EventCanceled, map[string]interface{}{
					"transferId": transferID,
					"fileID":     fileIDStr,
					"peerIP":     peerIPStr,
				})
				return
			}
			log.Printf("Error downloading file %s from %s: %v", fileIDStr, remoteAddr, err)

			emitEvent(EventError, map[string]interface{}{
				"error":      err.Error(),
				"fileID":     fileIDStr,
				"peerIP":     peerIPStr,
				"transferId": transferID,
			})
		} else {
			log.Printf("Successfully downloaded file %s from %s to %s", fileIDStr, remoteAddr, savePathStr)

			emitEvent(EventSuccess, map[string]interface{}{
				"success":    true,
				"fileID":     fileIDStr,
				"savePath":   savePathStr,
				"transferId": transferID,
			})
		}
	}()
}

//export ShareFileWithId
func ShareFileWithId(filePath *C.char, transferID *C.char) *C.char {
	mu.Lock()
	defer mu.Unlock()

	filePathStr := C.GoString(filePath)
	transferIDStr := C.GoString(transferID)
	if transferIDStr == "" {
		transferIDStr = newTransferID()
	}
	log.Printf("Registering file for sharing: %s (transfer %s)", filePathStr, transferIDStr)

	if globalStorage == nil {
		log.Printf("Storage manager not initialized")
		emitEvent(EventError, map[string]interface{}{
			"error":      "storage manager not initialized",
			"transferId": transferIDStr,
		})
		return C.CString("")
	}

	metadata, err := globalStorage.RegisterFile(filePathStr)
	if err != nil {
		log.Printf("Error registering file %s: %v", filePathStr, err)
		emitEvent(EventError, map[string]interface{}{
			"error":      err.Error(),
			"transferId": transferIDStr,
		})
		return C.CString("")
	}

	emitEvent(EventProgress, map[string]interface{}{
		"type":       "progress",
		"id":         transferIDStr,
		"value":      1.0,
		"fileID":     metadata.ID,
		"localPath":  filePathStr,
		"bytesRead":  metadata.Size,
		"bytesTotal": metadata.Size,
	})

	emitEvent(EventSuccess, map[string]interface{}{
		"success":    true,
		"fileID":     metadata.ID,
		"transferId": transferIDStr,
	})

	return C.CString(metadata.ID)
}

//export DownloadFileWithId
func DownloadFileWithId(peerIP *C.char, fileID *C.char, savePath *C.char, transferID *C.char) {
	mu.Lock()
	defer mu.Unlock()

	peerIPStr := C.GoString(peerIP)
	fileIDStr := C.GoString(fileID)
	savePathStr := C.GoString(savePath)
	transferIDStr := C.GoString(transferID)
	if transferIDStr == "" {
		transferIDStr = newTransferID()
	}

	log.Printf("Starting download: file %s from %s to %s (transfer %s)", fileIDStr, peerIPStr, savePathStr, transferIDStr)

	if globalTransport == nil {
		log.Printf("Transport layer not initialized. Skipping download.")
		emitEvent(EventError, map[string]interface{}{
			"error":      "transport layer not initialized",
			"fileID":     fileIDStr,
			"peerIP":     peerIPStr,
			"transferId": transferIDStr,
		})
		return
	}

	remoteAddr := fmt.Sprintf("%s:8080", peerIPStr)
	ctx, cancel := context.WithCancel(context.Background())
	registerTransfer(transferIDStr, cancel)

	go func() {
		err := globalTransport.DownloadFile(ctx, remoteAddr, fileIDStr, savePathStr, func(done, total uint64) {
			value := 0.0
			if total > 0 {
				value = float64(done) / float64(total)
			}
			emitEvent(EventProgress, map[string]interface{}{
				"type":       "progress",
				"id":         transferIDStr,
				"value":      value,
				"fileID":     fileIDStr,
				"peerIP":     peerIPStr,
				"savePath":   savePathStr,
				"bytesRead":  done,
				"bytesTotal": total,
			})
		})
		removeTransfer(transferIDStr)
		if err != nil {
			if ctx.Err() != nil {
				emitEvent(EventCanceled, map[string]interface{}{
					"transferId": transferIDStr,
					"fileID":     fileIDStr,
					"peerIP":     peerIPStr,
				})
				return
			}
			emitEvent(EventError, map[string]interface{}{
				"error":      err.Error(),
				"fileID":     fileIDStr,
				"peerIP":     peerIPStr,
				"transferId": transferIDStr,
			})
			return
		}
		emitEvent(EventSuccess, map[string]interface{}{
			"success":    true,
			"fileID":     fileIDStr,
			"savePath":   savePathStr,
			"transferId": transferIDStr,
		})
	}()
}

//export CancelTransfer
func CancelTransfer(transferID *C.char) {
	transferIDStr := C.GoString(transferID)
	if transferIDStr == "" {
		return
	}
	if cancelTransfer(transferIDStr) {
		emitEvent(EventCanceled, map[string]interface{}{
			"transferId": transferIDStr,
		})
	}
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
