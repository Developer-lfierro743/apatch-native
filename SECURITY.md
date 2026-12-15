# Security Policy

## Development status

APatch Native is experimental software.

It operates with elevated Android privileges and
must not be treated as a hardened security sandbox.

## Security architecture

- Root-owned persistent configuration
- Restricted configuration permissions
- Isolated Linux namespaces
- Localhost-only default port bindings
- Explicit external port exposure
- Unix control socket authorization
- Peer credential validation
- Container identity verification
- Configuration input validation

## Important limitations

Containers share the Android host kernel.

Kernel vulnerabilities, privileged container workloads
and exposed network services may affect host security.

Do not run untrusted workloads without understanding
the associated risks.

## Reporting vulnerabilities

Please report vulnerabilities privately to the
repository maintainer.

Avoid publishing exploit details before a fix
or mitigation is available.

Do not include passwords, authentication tokens,
private keys or other sensitive information in reports.

## Supported versions

Only the latest development release is currently
considered for security fixes.

No long-term support guarantees are provided.
