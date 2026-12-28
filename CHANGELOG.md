# Changelog

## 0.1.0-dev.14 - Hybrid Memory Management

### Added
- Hybrid cgroup memory management commands.
- `apn-cgroup memory-configure` and `memory-exec` subcommands.
- Resource configuration with memory and swap limits.
- Resource boot reconciliation during service startup.
- Web UI service integration.

### Improved
- Resource configuration packaged, installed and verified.
- Boot service reconciles resource state per host boot.
- Startup scripts apply configured memory limits.

### Pending
- CPU and process limit enforcement.
- Memory accounting verification under load.
- Full restart and reboot regression testing.

## 0.1.0-dev.13 - Hybrid Cgroup and OCI Integration

### Added
- Native hybrid cgroup resource management helper.
- Host PID controller inspection and authorized activation.
- Persistent PID activation state and recovery handling.
- Verified namespace bootstrap identity.
- Bounded bootstrap synchronization barrier.
- Automatic launcher placement in a separate cgroup.
- Automatic guest PID controller delegation when available.
- Bootstrap helper packaging and installer validation.

### Improved
- Startup lock and cleanup ordering.
- Exact bootstrap command-line verification.
- Separation of production and experimental builds.

### Verified
- Native Docker and Podman execution.
- OCI networking, persistent volumes and port publishing.
- Docker and Podman PID limit enforcement.
- Isolated automatic namespace and cgroup integration.
- Production Go unit tests and Android shell syntax checks.

### Pending
- Permanent lifecycle runtime validation.
- Graceful shutdown and abnormal termination recovery.
- Authorized host PID activation across Android reboots.
- Full restart and reboot regression testing.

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
