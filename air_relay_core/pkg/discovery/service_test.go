package discovery

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// ─── NewService ───────────────────────────────────────────────────────────────

func TestNewService_Defaults(t *testing.T) {
	svc := NewService(8080)

	if svc.serviceName != "_airrelay._tcp" {
		t.Errorf("unexpected service name: %q", svc.serviceName)
	}
	if svc.port != 8080 {
		t.Errorf("unexpected port: %d", svc.port)
	}
	if svc.devices == nil {
		t.Error("devices map should be initialized")
	}
	if svc.stopCh == nil {
		t.Error("stopCh should be initialized")
	}
}

func TestNewService_InstanceNameContainsHostname(t *testing.T) {
	svc := NewService(9090)
	if svc.instanceName == "" {
		t.Error("instanceName should not be empty")
	}
	// Instance name should follow the pattern "AirRelay on <hostname>"
	if len(svc.instanceName) < len("AirRelay on ") {
		t.Errorf("instanceName too short: %q", svc.instanceName)
	}
}

// ─── SetCallbacks ─────────────────────────────────────────────────────────────

func TestSetCallbacks(t *testing.T) {
	svc := NewService(8080)

	foundCalled := false
	lostCalled := false

	svc.SetCallbacks(
		func(*Device) { foundCalled = true },
		func(string) { lostCalled = true },
	)

	if svc.onDeviceFound == nil {
		t.Error("onDeviceFound callback should be set")
	}
	if svc.onDeviceLost == nil {
		t.Error("onDeviceLost callback should be set")
	}

	svc.onDeviceFound(&Device{})
	svc.onDeviceLost("key")

	if !foundCalled {
		t.Error("onDeviceFound was not invoked")
	}
	if !lostCalled {
		t.Error("onDeviceLost was not invoked")
	}
}

// ─── GetDevices ───────────────────────────────────────────────────────────────

func TestGetDevices_Empty(t *testing.T) {
	svc := NewService(8080)
	devices := svc.GetDevices()
	if devices == nil {
		t.Error("GetDevices should return non-nil slice even when empty")
	}
	if len(devices) != 0 {
		t.Errorf("expected 0 devices, got %d", len(devices))
	}
}

func TestGetDevices_ReturnsAllDevices(t *testing.T) {
	svc := NewService(8080)

	svc.deviceMutex.Lock()
	svc.devices["192.168.1.1:8080"] = &Device{Name: "DeviceA", Addr: "192.168.1.1", Port: 8080, IsOnline: true}
	svc.devices["192.168.1.2:8080"] = &Device{Name: "DeviceB", Addr: "192.168.1.2", Port: 8080, IsOnline: true}
	svc.deviceMutex.Unlock()

	devices := svc.GetDevices()
	if len(devices) != 2 {
		t.Errorf("expected 2 devices, got %d", len(devices))
	}
}

func TestGetDevices_IsConcurrentlySafe(t *testing.T) {
	svc := NewService(8080)
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			svc.deviceMutex.Lock()
			key := fmt.Sprintf("192.168.1.%d:8080", i)
			svc.devices[key] = &Device{Name: fmt.Sprintf("Device%d", i)}
			svc.deviceMutex.Unlock()
			_ = svc.GetDevices()
		}(i)
	}
	wg.Wait()
}

// ─── checkOfflineDevices ──────────────────────────────────────────────────────

func TestCheckOfflineDevices_MarksStaleDeviceOffline(t *testing.T) {
	svc := NewService(8080)

	lost := make(chan string, 1)
	svc.SetCallbacks(nil, func(key string) { lost <- key })

	// Insert a device that was last seen >60 seconds ago
	svc.deviceMutex.Lock()
	svc.devices["10.0.0.1:8080"] = &Device{
		Name:     "StaleDevice",
		Addr:     "10.0.0.1",
		Port:     8080,
		LastSeen: time.Now().Add(-90 * time.Second),
		IsOnline: true,
	}
	svc.deviceMutex.Unlock()

	svc.checkOfflineDevices()

	svc.deviceMutex.RLock()
	device := svc.devices["10.0.0.1:8080"]
	svc.deviceMutex.RUnlock()

	if device.IsOnline {
		t.Error("expected device to be marked offline after timeout")
	}

	// Wait for the callback goroutine without a fixed sleep.
	select {
	case key := <-lost:
		if key != "10.0.0.1:8080" {
			t.Errorf("expected onDeviceLost to be called with key '10.0.0.1:8080', got %q", key)
		}
	case <-time.After(time.Second):
		t.Error("expected onDeviceLost to be called")
	}
}

func TestCheckOfflineDevices_KeepsRecentDeviceOnline(t *testing.T) {
	svc := NewService(8080)

	svc.SetCallbacks(nil, func(string) {
		t.Error("onDeviceLost should NOT be called for a recently seen device")
	})

	svc.deviceMutex.Lock()
	svc.devices["10.0.0.2:8080"] = &Device{
		Name:     "FreshDevice",
		Addr:     "10.0.0.2",
		Port:     8080,
		LastSeen: time.Now(),
		IsOnline: true,
	}
	svc.deviceMutex.Unlock()

	svc.checkOfflineDevices()

	svc.deviceMutex.RLock()
	device := svc.devices["10.0.0.2:8080"]
	svc.deviceMutex.RUnlock()

	if !device.IsOnline {
		t.Error("expected device to remain online")
	}
}

func TestCheckOfflineDevices_DoesNotFireCallbackTwice(t *testing.T) {
	svc := NewService(8080)

	callCount := 0
	svc.SetCallbacks(nil, func(string) { callCount++ })

	svc.deviceMutex.Lock()
	svc.devices["10.0.0.3:8080"] = &Device{
		Name:     "AlreadyOffline",
		LastSeen: time.Now().Add(-90 * time.Second),
		IsOnline: false, // already offline — callback must NOT fire again
	}
	svc.deviceMutex.Unlock()

	svc.checkOfflineDevices()
	time.Sleep(10 * time.Millisecond)

	if callCount != 0 {
		t.Errorf("onDeviceLost should not be called for already-offline device, called %d times", callCount)
	}
}

// ─── Device struct ────────────────────────────────────────────────────────────

func TestDevice_Fields(t *testing.T) {
	now := time.Now()
	d := &Device{
		Name:     "MyDevice",
		Addr:     "192.168.0.10",
		Port:     7777,
		Info:     []string{"key=val"},
		LastSeen: now,
		IsOnline: true,
	}

	if d.Name != "MyDevice" {
		t.Errorf("unexpected Name: %q", d.Name)
	}
	if d.Addr != "192.168.0.10" {
		t.Errorf("unexpected Addr: %q", d.Addr)
	}
	if d.Port != 7777 {
		t.Errorf("unexpected Port: %d", d.Port)
	}
	if len(d.Info) != 1 || d.Info[0] != "key=val" {
		t.Errorf("unexpected Info: %v", d.Info)
	}
	if !d.IsOnline {
		t.Error("expected IsOnline to be true")
	}
}
