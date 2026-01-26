# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in slush, please report it responsibly.

**Do not open a public issue.**

Instead, please email security concerns to the maintainers or use GitHub's private vulnerability reporting feature.

## Supported Versions

Only the latest minor version receives security updates.

| Version | Supported          |
| ------- | ------------------ |
| latest  | :white_check_mark: |
| < latest| :x:                |

## Security Considerations

slush is a service locator with cryptographic access control. Security-relevant aspects:

- **Guard functions**: User-provided guards control service access. Ensure guards validate context appropriately.
- **Global registry**: The registry is global by design (Go generics constraint). Test isolation requires explicit `Reset()` calls.
- **No credential storage**: slush does not store credentials; it delegates validation to guard functions.
