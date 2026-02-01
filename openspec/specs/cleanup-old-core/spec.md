# cleanup-old-core Specification

## Purpose
TBD - created by archiving change cleanup-old-core. Update Purpose after archive.
## Requirements
### Requirement: Check old core directory
The system SHALL check for any remaining files or subdirectories in the old `core/` directory.

#### Scenario: Directory inspection
- **WHEN** the cleanup process runs
- **THEN** all files in the old core directory are identified
- **AND** appropriate action is taken for each file

### Requirement: Migrate remaining content
Any remaining Go files or configurations in `core/` SHALL be moved to the appropriate location in `air_relay_core/`.

#### Scenario: Content migration
- **WHEN** files remain in the old core directory
- **THEN** they are moved to the correct location in the new structure

### Requirement: Remove old directory
The `core/` directory SHALL be removed when it becomes empty after cleanup.

#### Scenario: Directory removal
- **WHEN** the core directory is empty after migration
- **THEN** it is safely removed from the project structure

