package discovery

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/hashicorp/mdns"
)

// Device represents a discovered AirRelay device
type Device struct {
	Name     string
	Addr     string
	Port     int
	Info     []string
	LastSeen time.Time
	IsOnline bool
}

// Service represents the mDNS discovery service
type Service struct {
	serviceName   string
	instanceName  string
	port          int
	stopCh        chan struct{}
	devices       map[string]*Device
	deviceMutex   sync.RWMutex
	onDeviceFound func(*Device)
	onDeviceLost  func(string)
	ctx           context.Context
	cancelFunc    context.CancelFunc
}

// NewService creates a new mDNS discovery service
func NewService(port int) *Service {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Service{
		serviceName:  "_airrelay._tcp",
		instanceName: fmt.Sprintf("AirRelay on %s", hostname),
		port:         port,
		stopCh:       make(chan struct{}),
		devices:      make(map[string]*Device),
		ctx:          ctx,
		cancelFunc:   cancel,
	}
}

// SetCallbacks sets callbacks for device discovery and loss
func (s *Service) SetCallbacks(onFound func(*Device), onLost func(string)) {
	s.onDeviceFound = onFound
	s.onDeviceLost = onLost
}

// StartBroadcast begins announcing the service on the local network
func (s *Service) StartBroadcast() error {
	info := []string{s.instanceName, "port", fmt.Sprintf("%d", s.port)}
	service, err := mdns.NewMDNSService(
		s.instanceName, // Instance name
		s.serviceName,  // Service name (_airrelay._tcp)
		"",             // Domain (use default)
		"",             // Host name (use default)
		s.port,         // Port
		nil,            // IPs (use default)
		info,           // TXT records
	)

	if err != nil {
		return fmt.Errorf("failed to create mDNS service: %w", err)
	}

	server, err := mdns.NewServer(&mdns.Config{Zone: service})
	if err != nil {
		return fmt.Errorf("failed to create mDNS server: %w", err)
	}

	log.Printf("Started mDNS broadcast: %s (%s) on port %d", s.instanceName, s.serviceName, s.port)

	// Keep the server running until stopped
	go func() {
		<-s.stopCh
		server.Shutdown()
	}()

	return nil
}

// StartListener begins listening for other AirRelay services on the local network
func (s *Service) StartListener(ctx context.Context) error {
	// Callers may pass nil to mean "run until StopBroadcast"; selecting on a nil
	// interface's Done() would panic.
	if ctx == nil {
		ctx = context.Background()
	}
	entriesCh := make(chan *mdns.ServiceEntry, 4)

	// Start the mDNS query in a goroutine
	go func() {
		for {
			select {
			case entry, ok := <-entriesCh:
				if !ok {
					// mdns.Lookup closes the channel when the query finishes;
					// without this the loop would spin on nil entries and panic.
					return
				}
				if entry == nil {
					continue
				}
				deviceKey := fmt.Sprintf("%s:%d", entry.AddrV4, entry.Port)

				s.deviceMutex.Lock()
				device, exists := s.devices[deviceKey]
				if !exists {
					// New device discovered
					device = &Device{
						Name:     entry.Name,
						Addr:     entry.AddrV4.String(),
						Port:     entry.Port,
						Info:     entry.InfoFields,
						LastSeen: time.Now(),
						IsOnline: true,
					}
					s.devices[deviceKey] = device
					if s.onDeviceFound != nil {
						go s.onDeviceFound(device)
					}
					log.Printf("Discovered AirRelay device: %s at %s:%d", device.Name, device.Addr, device.Port)
				} else {
					// Existing device - update last seen time
					device.LastSeen = time.Now()
					device.IsOnline = true
					device.Name = entry.Name
				}
				s.deviceMutex.Unlock()
			case <-ctx.Done():
				return
			case <-s.stopCh:
				return
			}
		}
	}()

	// Start monitoring for device changes (periodic scan)
	go s.monitorDevices()

	// Perform initial mDNS query
	go func() {
		err := mdns.Lookup(s.serviceName, entriesCh)
		if err != nil {
			log.Printf("Initial mDNS lookup failed: %v", err)
		}
	}()

	// Continuous discovery
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				entriesCh := make(chan *mdns.ServiceEntry, 4)

				go func() {
					for entry := range entriesCh {
						deviceKey := fmt.Sprintf("%s:%d", entry.AddrV4, entry.Port)

						s.deviceMutex.Lock()
						device, exists := s.devices[deviceKey]
						if !exists {
							// New device discovered
							device = &Device{
								Name:     entry.Name,
								Addr:     entry.AddrV4.String(),
								Port:     entry.Port,
								Info:     entry.InfoFields,
								LastSeen: time.Now(),
								IsOnline: true,
							}
							s.devices[deviceKey] = device
							if s.onDeviceFound != nil {
								go s.onDeviceFound(device)
							}
							log.Printf("Discovered AirRelay device: %s at %s:%d", device.Name, device.Addr, device.Port)
						} else {
							// Existing device - update last seen time
							device.LastSeen = time.Now()
							device.IsOnline = true
							device.Name = entry.Name
						}
						s.deviceMutex.Unlock()
					}
				}()

				err := mdns.Lookup(s.serviceName, entriesCh)
				if err != nil {
					log.Printf("Periodic mDNS lookup failed: %v", err)
				}
			case <-ctx.Done():
				return
			case <-s.stopCh:
				return
			}
		}
	}()

	return nil
}

// monitorDevices periodically checks for offline devices
func (s *Service) monitorDevices() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.checkOfflineDevices()
		case <-s.ctx.Done():
			return
		case <-s.stopCh:
			return
		}
	}
}

// checkOfflineDevices identifies and removes devices that haven't been seen recently
func (s *Service) checkOfflineDevices() {
	s.deviceMutex.Lock()
	defer s.deviceMutex.Unlock()

	now := time.Now()
	for key, device := range s.devices {
		// Consider device offline if not seen for 60 seconds
		if now.Sub(device.LastSeen) > 60*time.Second {
			if device.IsOnline {
				// Device went offline
				device.IsOnline = false
				if s.onDeviceLost != nil {
					go s.onDeviceLost(key)
				}
				log.Printf("AirRelay device went offline: %s at %s", device.Name, key)
			}
		}
	}
}

// GetDevices returns a copy of the currently known devices
func (s *Service) GetDevices() []*Device {
	s.deviceMutex.RLock()
	defer s.deviceMutex.RUnlock()

	devices := make([]*Device, 0, len(s.devices))
	for _, device := range s.devices {
		devices = append(devices, device)
	}
	return devices
}

// StopBroadcast stops the mDNS announcement
func (s *Service) StopBroadcast() {
	s.cancelFunc()
	close(s.stopCh)
}
