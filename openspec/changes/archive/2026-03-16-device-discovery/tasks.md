## 1. Project Scaffolding

- [x] 1.1 Create core/ directory structure for Go module
- [x] 1.2 Initialize Go module with go mod init air-relay/core
- [x] 1.3 Add required dependencies (hashicorp/mdns, quic-go/quic-go)
- [x] 1.4 Create basic directory structure (core/discovery/, core/transport/, etc.)

## 2. mDNS Discovery Implementation

- [x] 2.1 Implement mDNS broadcaster to announce AirRelay service
- [x] 2.2 Implement mDNS listener to discover other AirRelay instances
- [x] 2.3 Add service metadata (device name, IP, port) to mDNS records
- [x] 2.4 Implement device list maintenance with network change detection
- [x] 2.5 Add proper error handling and logging for mDNS operations

## 3. C-ABI Exports for Flutter Integration

- [x] 3.1 Create CGO bridge functions for device discovery
- [x] 3.2 Implement InitCore function for global context initialization
- [x] 3.3 Implement StartDiscovery function for mDNS operations
- [x] 3.4 Add proper memory management for C string conversions
- [x] 3.5 Add callback mechanism for event notifications to Flutter

## 4. Testing and Validation

- [x] 4.1 Create unit tests for mDNS discovery functionality
- [x] 4.2 Test cross-platform compilation (at least desktop targets)
- [x] 4.3 Validate C-ABI interface compatibility with Flutter FFI
- [x] 4.4 Test device discovery between multiple instances on LAN