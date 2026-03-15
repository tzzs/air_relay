//go:build integration

package discovery

import (
	"context"
	"testing"
	"time"
)

// TestMultiInstanceDiscovery verifies that two Service instances on the same machine
// can discover each other via mDNS multicast on the local network interface.
func TestMultiInstanceDiscovery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	foundCh := make(chan *Device, 4)

	serviceA := NewService(18081)
	serviceA.SetCallbacks(func(d *Device) { foundCh <- d }, nil)

	serviceB := NewService(18082)
	serviceB.SetCallbacks(func(d *Device) { foundCh <- d }, nil)

	if err := serviceA.StartBroadcast(); err != nil {
		t.Fatalf("serviceA StartBroadcast: %v", err)
	}
	defer serviceA.StopBroadcast()

	if err := serviceB.StartBroadcast(); err != nil {
		t.Fatalf("serviceB StartBroadcast: %v", err)
	}
	defer serviceB.StopBroadcast()

	if err := serviceA.StartListener(ctx); err != nil {
		t.Fatalf("serviceA StartListener: %v", err)
	}
	if err := serviceB.StartListener(ctx); err != nil {
		t.Fatalf("serviceB StartListener: %v", err)
	}

	select {
	case device := <-foundCh:
		if device.Addr == "" {
			t.Error("discovered device has empty Addr")
		}
		if !device.IsOnline {
			t.Error("discovered device should be IsOnline=true")
		}
		t.Logf("discovered: %s at %s:%d", device.Name, device.Addr, device.Port)
	case <-ctx.Done():
		t.Fatal("timeout: no device discovered within 30s — ensure a network interface with mDNS multicast is available")
	}
}
