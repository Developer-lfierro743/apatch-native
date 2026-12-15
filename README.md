# APatch Native

A native Linux container runtime for rooted Android devices.

APatch Native runs Linux distributions directly on the
Android host kernel using Linux namespaces, cgroups,
isolated networking and systemd.

No CPU emulation. No separate guest kernel.

## Development status

Current version: 0.1.0-dev.12

Experimental software under active development.
Not yet recommended for production workloads.

## Features

- Native ARM64 Linux containers
- Ubuntu 24.04 LTS
- systemd as container PID 1
- Go-based command-line interface
- On-demand container startup and shutdown
- Isolated network namespaces
- Virtual Ethernet networking
- Automatic network reconciliation
- TCP port publishing
- Transactional port configuration
- Persistent runtime configuration
- Configurable root filesystem and SSH identity
- Live resource monitoring
- JSON output
- System diagnostics
- Shell completion

## Architecture

    Android Host
        |
        APatch Native
        |
        Runtime Supervisor
        |
        Linux Namespaces + Cgroups
        |
        Ubuntu Container
        |
        systemd + Linux Applications

## Components

| Component | Responsibility |
|-----------|----------------|
| apn | Command-line interface |
| apn-netd | Network management |
| apn-portd | TCP port publishing |
| apn-portctl | Privileged port control |
| Supervisor | Container lifecycle management |

## Requirements

- ARM64 Android device
- APatch root access
- Compatible Android kernel
- Required Linux namespace support
- Compatible cgroup configuration
- Virtual Ethernet support
- Sufficient memory and storage

## CLI

    apn start
    apn stop
    apn restart
    apn status
    apn info
    apn doctor
    apn login
    apn exec uname -a
    apn stats
    apn stats --live
    apn ports status

## Persistent configuration

    /data/adb/apatch-native/config/

Configuration is preserved across module upgrades.

## Tested environment

- Motorola Moto G Stylus 5G (2024)
- Android 15
- Snapdragon 6 Gen 1
- ARM64
- Boston Container Kernel
- Ubuntu 24.04.5 LTS

Other devices may work with compatible kernels,
but cross-device compatibility is not yet verified.

## Current limitations

- Automatic root filesystem provisioning is pending.
- Container memory accounting is incomplete.
- Docker and Podman compatibility is not yet verified.
- Port publishing currently supports TCP.
- Internal networking uses a fixed subnet.
- Root access is required.

## Installation

Fresh installation instructions are under development.

The current release candidate is intended for upgrading
an existing configured APatch Native environment.

## Related projects

- Boston Container Kernel
- APatch Chroot
- Android Subsystem for Linux (ASL)

## Author

Luis - Novusforge Studios
