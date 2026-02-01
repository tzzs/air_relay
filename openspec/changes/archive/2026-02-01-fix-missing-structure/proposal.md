## Why

The current project structure doesn't fully comply with the OpenSpec specification in openspec/specs/air-relay.md. There are missing required files like Makefile in air_relay_core and main.dart in air_relay_app/lib/ that need to be added to meet the specification.

## What Changes

- Add Makefile to air_relay_core directory with cross-compilation scripts
- Add main.dart placeholder to air_relay_app/lib/ directory
- Add any other missing structural elements

## Capabilities

### New Capabilities
- `fix-missing-structure`: Add missing files required by OpenSpec specification

## Impact

- `air_relay_core/`: Add Makefile with build scripts
- `air_relay_app/lib/`: Add main.dart placeholder