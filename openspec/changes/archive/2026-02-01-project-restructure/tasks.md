## 1. Create New Directory Structure

- [x] 1.1 Create air_relay_core/ directory with subdirectories (cmd/, pkg/, bridge/, etc.)
- [x] 1.2 Create air_relay_app/ directory with subdirectories (lib/, native/)
- [x] 1.3 Create scripts/ directory

## 2. Move Core Go Code

- [x] 2.1 Move discovery module to air_relay_core/pkg/discovery/
- [x] 2.2 Move bridge.go to air_relay_core/bridge/
- [x] 2.3 Create placeholder directories for transport and storage modules
- [x] 2.4 Move main.go to air_relay_core/cmd/

## 3. Update Import Paths and Dependencies

- [x] 3.1 Update import paths in Go files to reflect new structure
- [x] 3.2 Update go.mod to reflect new module structure

## 4. Verify Functionality

- [x] 4.1 Test that all moved code still compiles and works correctly
- [x] 4.2 Verify directory structure matches OpenSpec specification