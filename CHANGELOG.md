# Changelog

## 0.1.0-dev.12 - Release Candidate

### Added

- Redesigned terminal interface
- Responsive terminal layouts
- Live resource monitoring
- JSON output
- System diagnostics
- Shell completion
- Lifecycle progress indicators
- Configurable SSH identity
- Configurable root filesystem
- Persistent configuration initialization

### Improved

- Signal handling and cancellation
- CLI error reporting
- Runtime portability
- Release packaging
- Configuration validation
- Cross-version SSH compatibility

### Fixed

- SSH identity dependency on installed module scripts
- Hardcoded prototype root filesystem paths
- Prototype-specific runtime identifiers

### Verification

- ARM64 compilation passed
- Release archive integrity passed
- SSH command execution passed
- Argument preservation passed
- Rollback backup verified
- Post-installation runtime verification pending

## 0.1.0-dev.11

- Port Manager V2
- TCP port publishing
- Explicit bind addresses
- Atomic port configuration updates
- Transactional listener reload
- Existing connection preservation
- Privileged Unix control socket
- Peer credential validation
- Persistent port mappings
