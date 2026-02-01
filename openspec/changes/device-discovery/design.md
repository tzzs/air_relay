## Context

The AirRelay system needs a foundational device discovery mechanism that enables peer-to-peer file sharing on local networks. Based on the OpenSpec requirements, we need to implement an mDNS-based discovery service in Go that can be exported to Flutter via C-ABI. The system should broadcast its presence and discover other AirRelay instances on the same network without requiring manual configuration.

## Goals / Non-Goals

**Goals:**
- Implement mDNS service that broadcasts AirRelay presence on local network
- Allow detection of other AirRelay instances on the same network
- Create Go module structure that supports cross-platform compilation
- Implement C-ABI compatible exports for Flutter integration
- Ensure zero-configuration discovery between devices

**Non-Goals:**
- Implement actual file transfer functionality (this will come in later phases)
- Implement UI components (these are in Flutter layer)
- Handle authentication or encryption (focus on discovery only)

## Decisions

### Decision 1: mDNS Library Selection
**Choice:** Use `github.com/hashicorp/mdns` library for mDNS implementation

**Rationale:** This is a well-maintained, production-ready mDNS library in Go that provides both server and client functionality. It handles the complexity of mDNS protocol implementation and is cross-platform compatible.

**Alternatives considered:**
- Custom implementation: Too complex and error-prone
- `github.com/grandcat/zeroconf`: Another good option but hashicorp/mdns has broader adoption

### Decision 2: Go Module Structure
**Choice:** Create a `core/` directory with a dedicated Go module for the AirRelay core functionality

**Rationale:** Separating the core functionality allows for cleaner cross-platform compilation and maintains separation of concerns between the Go core and Flutter UI.

### Decision 3: C-ABI Export Strategy
**Choice:** Use CGO with `//export` directives to create C-compatible function interfaces

**Rationale:** This is the standard approach for exposing Go functions to other languages like Flutter/Dart via FFI. It allows us to maintain Go's performance and safety while providing clean interfaces for Flutter.

## Risks / Trade-offs

**[Network conflicts]** → Mitigation: Use unique service name (`_airrelay._tcp`) to avoid conflicts with other services
**[Cross-platform compatibility]** → Mitigation: Test compilation on major platforms (Windows, macOS, Linux, Android, iOS) early
**[Memory leaks in CGO]** → Mitigation: Careful management of C memory allocations and ensuring proper cleanup
**[mDNS performance]** → Mitigation: Implement proper cleanup of mDNS connections and avoid resource leaks