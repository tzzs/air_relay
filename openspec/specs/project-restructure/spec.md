# project-restructure Specification

## Purpose
TBD - created by archiving change project-restructure. Update Purpose after archive.
## Requirements
### Requirement: Proper Monorepo Structure
The project SHALL follow the OpenSpec-defined directory structure with distinct core and app components.

#### Scenario: Directory structure exists
- **WHEN** a developer clones the repository
- **THEN** the project contains `air_relay_core/` and `air_relay_app/` directories as specified
- **AND** each follows the defined internal structure

### Requirement: Go Core Module Migration
The existing Go code in `core/` SHALL be moved to `air_relay_core/` maintaining all functionality.

#### Scenario: Core code relocated
- **WHEN** the restructure is complete
- **THEN** all Go core functionality exists in `air_relay_core/` directory
- **AND** existing functionality remains unchanged

### Requirement: Flutter App Structure Preparation
The `air_relay_app/` directory SHALL be prepared with proper subdirectories for Flutter integration.

#### Scenario: App structure ready
- **WHEN** Flutter developers begin work
- **THEN** they find properly structured directories for FFI bindings and native libraries
- **AND** they can integrate with the Go core as specified

