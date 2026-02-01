## Context

After restructuring the project according to OpenSpec, there may be residual content in the old `core/` directory that needs to be addressed. This could include remaining files, empty directories, or configuration files that should either be moved to the new structure or safely removed.

## Goals / Non-Goals

**Goals:**
- Identify any remaining content in the `core/` directory
- Migrate any remaining files to the appropriate location in the new structure
- Remove the old directory completely when it's empty
- Ensure no functionality is lost during cleanup

**Non-Goals:**
- Modify any existing functionality in the new structure
- Change any implementation details of existing code

## Decisions

### Decision 1: Comprehensive Scan Approach
**Choice:** Thoroughly scan the old core directory for any remaining files before cleanup

**Rationale:** This ensures no important files are accidentally deleted during the cleanup process.

### Decision 2: Selective Migration
**Choice:** Only migrate files that are relevant to the new structure, delete irrelevant files

**Rationale:** Maintains the integrity of the new structure while ensuring important files aren't lost.