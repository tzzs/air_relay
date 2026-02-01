## Why

During the project restructure, some content may have been left in the old `core/` directory or the directory wasn't completely removed. This cleanup task will ensure all remaining content is either migrated to the new structure or properly removed to maintain a clean project organization.

## What Changes

- Check for any remaining content in the old `core/` directory
- Move any remaining content to appropriate locations in the new structure
- Remove the old `core/` directory if empty

## Capabilities

### New Capabilities
- `cleanup-old-core`: Clean up and finalize the project restructuring by removing the old core directory

## Impact

- `core/`: Remove old directory after migration/cleanup
- Potentially update `air_relay_core/` if any files need to be moved there