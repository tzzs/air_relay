## Why

The AirRelay system needs foundational infrastructure to enable cross-platform file sharing. Device discovery is critical for users to find nearby devices on the same network without manual IP configuration. This establishes the core project structure and mDNS discovery mechanism that will power the entire application.

## What Changes

- Initialize project structure with Go core and Flutter integration points
- Implement mDNS-based device discovery service to broadcast and detect AirRelay instances on local networks
- Create cross-platform Go module with C-style exports for Flutter integration
- Establish foundation for QUIC-based file transfer protocol

## Capabilities

### New Capabilities
- `device-discovery`: Service to announce device presence and discover other AirRelay instances on LAN
- `project-scaffolding`: Basic project structure with Go core module and cross-compilation setup

### Modified Capabilities

## Impact

- Creates new `core/` directory with Go module
- Adds mDNS discovery functionality
- Establishes C-ABI export patterns for Flutter interop
- Sets up cross-platform build infrastructure