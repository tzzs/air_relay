## ADDED Requirements

### Requirement: Go module initialization
The project SHALL have a properly initialized Go module in a `core/` directory with necessary dependencies for mDNS and cross-platform compilation.

#### Scenario: Go module setup
- **WHEN** developer runs initial setup commands
- **THEN** the core Go module is initialized with required dependencies

### Requirement: Cross-platform compilation support
The Go core SHALL support compilation to multiple targets including desktop and mobile platforms through CGO exports.

#### Scenario: Building for different platforms
- **WHEN** cross-compilation commands are executed
- **THEN** the system produces appropriate shared libraries for each target platform

### Requirement: C-ABI compatible exports
The Go core SHALL provide C-compatible function exports that can be consumed by Flutter via FFI.

#### Scenario: Flutter integration
- **WHEN** Flutter application calls core functions via FFI
- **THEN** the calls are properly routed to Go functions with appropriate type conversions

### Requirement: Standard project structure
The project SHALL follow the structure defined in the main OpenSpec with `core/` directory containing Go code and proper integration points.

#### Scenario: Project initialization
- **WHEN** the project scaffolding is complete
- **THEN** the directory structure follows the defined architecture with separated concerns