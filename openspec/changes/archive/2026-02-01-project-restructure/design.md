## Context

The project currently has a `core/` directory that doesn't follow the OpenSpec-defined structure. We need to restructure it according to the specification in `openspec/specs/air-relay.md`.

## Goals / Non-Goals

**Goals:**
- Move existing Go code to the proper `air_relay_core/` directory structure
- Create all required directories as per OpenSpec
- Maintain all existing functionality during the move
- Prepare the project for future Flutter integration

**Non-Goals:**
- Modify any existing functionality
- Add new features
- Change any implementation details

## Decisions

### Decision 1: Directory Restructure Approach
**Choice:** Use a systematic approach moving files and updating import paths accordingly

**Rationale:** This follows the exact structure defined in the OpenSpec and maintains the separation of concerns.

### Decision 2: Go Module Path Updates
**Choice:** Update import paths in Go files to reflect the new directory structure

**Rationale:** Go modules require proper import paths to function correctly.

## Risks / Trade-offs

**[Import path changes]** → Mitigation: Carefully update all import statements to reflect new directory structure
**[Breaking existing references]** → Mitigation: Verify functionality after restructuring is complete