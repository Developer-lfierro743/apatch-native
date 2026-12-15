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
- [ ] dev.12 production verification

## dev.13 - Provisioning

- [ ] Automatic Ubuntu root filesystem installation
- [ ] Distribution selection
- [ ] User account creation
- [ ] SSH configuration
- [ ] Installation recovery
- [ ] Root filesystem integrity verification

## dev.14 - Resource management

- [ ] Cgroup controller detection
- [ ] Container memory accounting
- [ ] CPU resource limits
- [ ] Memory resource limits
- [ ] Process limits

## dev.15 - OCI compatibility

- [ ] Docker compatibility testing
- [ ] Podman compatibility testing
- [ ] Storage driver evaluation
- [ ] Container networking verification

## Future development

- [ ] Rootless OCI workloads
- [ ] Configurable network subnets
- [ ] UDP port publishing
- [ ] GPU acceleration
- [ ] Desktop integration
- [ ] Multi-device compatibility
- [ ] ASL unified runtime integration

## Stable release

Version 0.1.0 requires documented installation,
reliable lifecycle management, security review,
recovery procedures and compatibility testing.
