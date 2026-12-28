# APatch Native Roadmap

This roadmap describes proposed development milestones.
Version assignments may change as development progresses.

## Development releases

- [x] Native Ubuntu execution
- [x] systemd integration
- [x] Container lifecycle management
- [x] Isolated networking
- [x] Automatic network reconciliation
- [x] TCP port publishing
- [x] Port Manager V2
- [x] Redesigned Go CLI
- [x] Portable runtime configuration
- [x] Hybrid memory management and resource configuration
- [x] Web UI service integration
- [ ] dev.12 production verification

## dev.13 - Provisioning

- [ ] Automatic Ubuntu root filesystem installation
- [ ] Distribution selection
- [ ] User account creation
- [ ] SSH configuration
- [ ] Installation recovery
- [ ] Root filesystem integrity verification

## dev.14 - Resource management

- [x] Cgroup controller detection
- [ ] Container memory accounting
- [ ] CPU resource limits
- [x] Memory resource limits
- [ ] Process limits

## dev.15 - OCI compatibility

- [x] Docker compatibility testing (verified in dev.13)
- [x] Podman compatibility testing (verified in dev.13)
- [ ] Storage driver evaluation
- [x] Container networking verification (verified in dev.13)

## Future development

- [ ] Rootless OCI workloads
- [ ] Configurable network subnets
- [ ] UDP port publishing
- [ ] GPU acceleration (experimental companion stack)
- [ ] Desktop integration (experimental companion)
- [ ] Multi-device compatibility
- [ ] ASL unified runtime integration

## Stable release

Version 0.1.0 requires documented installation,
reliable lifecycle management, security review,
recovery procedures and compatibility testing.