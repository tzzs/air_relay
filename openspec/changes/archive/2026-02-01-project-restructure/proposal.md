## Why

The current project structure does not follow the OpenSpec-defined architecture for the AirRelay system. According to the specification in openspec/specs/air-relay.md, the project should follow a Monorepo pattern with distinct air_relay_core/ and air_relay_app/ directories. This restructure is critical to ensure proper separation of concerns and to enable the Flutter integration via FFI as designed.

## What Changes

- Move existing Go core code from `core/` to `air_relay_core/`
- Create proper directory structure: `cmd/`, `pkg/discovery/`, `pkg/transport/`, `pkg/storage/`, `bridge/`
- Move existing discovery module to the proper location
- Create placeholder directories for transport and storage modules
- Create air_relay_app/ directory structure with lib/ffi/ and native/ directories
- Create scripts/ directory for automation

## Capabilities

### New Capabilities
- `project-restructure`: Restructure project to follow OpenSpec architecture with proper Monorepo pattern

## Impact

- `core/`: Move to `air_relay_core/`
- `openspec/specs/air-relay.md`: The defining specification for this structure
- New directory structure following Go module best practices