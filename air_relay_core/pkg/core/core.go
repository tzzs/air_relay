package core

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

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

func RegisterTransfer(id string, cancel context.CancelFunc) {
	transferMu.Lock()
	defer transferMu.Unlock()
	transferHandles[id] = transferHandle{cancel: cancel}
}

func RemoveTransfer(id string) {
	transferMu.Lock()
	defer transferMu.Unlock()
	delete(transferHandles, id)
}

func CancelTransfer(id string) bool {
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

func NewTransferID() string {
	return fmt.Sprintf("tx_%d", time.Now().UnixNano())
}

// EmitEvent emits an event to the callback function
func EmitEvent(eventType int, payload map[string]interface{}) {
	if payload == nil {
		payload = map[string]interface{}{}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	// In the core package, we won't actually call the C callback
	// This function would be adapted based on the actual callback mechanism
	log.Printf("Event %d: %v", eventType, string(data))
}

// Init initializes the core services
func Init(configJSON string) int {
	mu.Lock()
	defer mu.Unlock()

	// Parse the config JSON to get storage directory
	var config map[string]interface{}
	if err := json.Unmarshal([]byte(configJSON), &config); err != nil {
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
	log.Printf("Initializing AirRelay Core with config: %s", configJSON)

	// Initialize the storage manager
	var err error
	globalStorage, err = storage.NewFileManager(storageDir)
	if err != nil {
		log.Printf("Error initializing storage manager: %v", err)
		return -1
	}

	return 0 // Success
}

// StartDiscovery starts the device discovery process
func StartDiscovery(serviceTag string) {
	mu.Lock()
	defer mu.Unlock()

	log.Printf("Starting discovery with tag: %s", serviceTag)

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

			EmitEvent(EventDeviceFound, map[string]interface{}{
				"device": device,
			})
		},
		func(deviceID string) {
			// Callback when device is lost
			EmitEvent(EventDeviceLost, map[string]interface{}{
				"deviceID": deviceID,
			})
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
		EmitEvent(EventError, map[string]interface{}{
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
			EmitEvent(EventError, map[string]interface{}{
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

// ShareFile registers a file for sharing and returns its ID
func ShareFile(filePath string) string {
	mu.Lock()
	defer mu.Unlock()

	log.Printf("Registering file for sharing: %s", filePath)

	// Check if storage manager is initialized
	if globalStorage == nil {
		log.Printf("Storage manager not initialized")
		return ""
	}

	// Register the file with the storage manager
	metadata, err := globalStorage.RegisterFile(filePath)
	if err != nil {
		log.Printf("Error registering file %s: %v", filePath, err)
		return ""
	}

	// Return the file ID
	return metadata.ID
}

// DownloadFile starts downloading a file from a peer
func DownloadFile(peerIP, fileID, savePath string) {
	mu.Lock()
	defer mu.Unlock()

	log.Printf("Starting download: file %s from %s to %s", fileID, peerIP, savePath)

	// In a real implementation, this would start the QUIC-based download
	// We'll use the transport layer to download the file
	if globalTransport == nil {
		log.Printf("Transport layer not initialized. Skipping download.")

		EmitEvent(EventError, map[string]interface{}{
			"error":  "transport layer not initialized",
			"fileID": fileID,
			"peerIP": peerIP,
		})
		return
	}

	// Construct the remote address
	remoteAddr := fmt.Sprintf("%s:8080", peerIP) // Default port for now

	// Perform the download
	ctx, cancel := context.WithCancel(context.Background())
	transferID := NewTransferID()
	RegisterTransfer(transferID, cancel)

	go func() {
		err := globalTransport.DownloadFile(ctx, remoteAddr, fileID, savePath, func(done, total uint64) {
			value := 0.0
			if total > 0 {
				value = float64(done) / float64(total)
			}
			EmitEvent(EventProgress, map[string]interface{}{
				"type":       "progress",
				"id":         transferID,
				"value":      value,
				"fileID":     fileID,
				"peerIP":     peerIP,
				"savePath":   savePath,
				"bytesRead":  done,
				"bytesTotal": total,
			})
		})
		RemoveTransfer(transferID)
		if err != nil {
			if ctx.Err() != nil {
				EmitEvent(EventCanceled, map[string]interface{}{
					"transferId": transferID,
					"fileID":     fileID,
					"peerIP":     peerIP,
				})
				return
			}
			log.Printf("Error downloading file %s from %s: %v", fileID, remoteAddr, err)

			EmitEvent(EventError, map[string]interface{}{
				"error":      err.Error(),
				"fileID":     fileID,
				"peerIP":     peerIP,
				"transferId": transferID,
			})
		} else {
			log.Printf("Successfully downloaded file %s from %s to %s", fileID, remoteAddr, savePath)

			EmitEvent(EventSuccess, map[string]interface{}{
				"success":    true,
				"fileID":     fileID,
				"savePath":   savePath,
				"transferId": transferID,
			})
		}
	}()
}

// ShareFileWithId registers a file for sharing with a specific transfer ID
func ShareFileWithId(filePath, transferID string) string {
	mu.Lock()
	defer mu.Unlock()

	if transferID == "" {
		transferID = NewTransferID()
	}
	log.Printf("Registering file for sharing: %s (transfer %s)", filePath, transferID)

	if globalStorage == nil {
		log.Printf("Storage manager not initialized")
		EmitEvent(EventError, map[string]interface{}{
			"error":      "storage manager not initialized",
			"transferId": transferID,
		})
		return ""
	}

	metadata, err := globalStorage.RegisterFile(filePath)
	if err != nil {
		log.Printf("Error registering file %s: %v", filePath, err)
		EmitEvent(EventError, map[string]interface{}{
			"error":      err.Error(),
			"transferId": transferID,
		})
		return ""
	}

	EmitEvent(EventProgress, map[string]interface{}{
		"type":       "progress",
		"id":         transferID,
		"value":      1.0,
		"fileID":     metadata.ID,
		"localPath":  filePath,
		"bytesRead":  metadata.Size,
		"bytesTotal": metadata.Size,
	})

	EmitEvent(EventSuccess, map[string]interface{}{
		"success":    true,
		"fileID":     metadata.ID,
		"transferId": transferID,
	})

	return metadata.ID
}

// DownloadFileWithId starts downloading a file from a peer with a specific transfer ID
func DownloadFileWithId(peerIP, fileID, savePath, transferID string) {
	mu.Lock()
	defer mu.Unlock()

	if transferID == "" {
		transferID = NewTransferID()
	}

	log.Printf("Starting download: file %s from %s to %s (transfer %s)", fileID, peerIP, savePath, transferID)

	if globalTransport == nil {
		log.Printf("Transport layer not initialized. Skipping download.")
		EmitEvent(EventError, map[string]interface{}{
			"error":      "transport layer not initialized",
			"fileID":     fileID,
			"peerIP":     peerIP,
			"transferId": transferID,
		})
		return
	}

	remoteAddr := fmt.Sprintf("%s:8080", peerIP)
	ctx, cancel := context.WithCancel(context.Background())
	RegisterTransfer(transferID, cancel)

	go func() {
		err := globalTransport.DownloadFile(ctx, remoteAddr, fileID, savePath, func(done, total uint64) {
			value := 0.0
			if total > 0 {
				value = float64(done) / float64(total)
			}
			EmitEvent(EventProgress, map[string]interface{}{
				"type":       "progress",
				"id":         transferID,
				"value":      value,
				"fileID":     fileID,
				"peerIP":     peerIP,
				"savePath":   savePath,
				"bytesRead":  done,
				"bytesTotal": total,
			})
		})
		RemoveTransfer(transferID)
		if err != nil {
			if ctx.Err() != nil {
				EmitEvent(EventCanceled, map[string]interface{}{
					"transferId": transferID,
					"fileID":     fileID,
					"peerIP":     peerIP,
				})
				return
			}
			EmitEvent(EventError, map[string]interface{}{
				"error":      err.Error(),
				"fileID":     fileID,
				"peerIP":     peerIP,
				"transferId": transferID,
			})
			return
		}
		EmitEvent(EventSuccess, map[string]interface{}{
			"success":    true,
			"fileID":     fileID,
			"savePath":   savePath,
			"transferId": transferID,
		})
	}()
}

// GetDevices returns the list of currently discovered devices
func GetDevices() string {
	mu.Lock()
	defer mu.Unlock()

	if globalDiscovery == nil {
		result := `[]`
		return result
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
		return "[]"
	}

	return string(result)
}