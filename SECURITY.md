# Security Policy

## Supported versions

Security fixes are applied to the latest release and the `main` branch.

## Reporting a vulnerability

Please do not open a public issue for a security vulnerability. Report it privately through [GitHub Security Advisories](https://github.com/Knuckles92/DLight/security/advisories/new) with a clear description of the issue and steps to reproduce.

Keep personal details, passwords, API keys, device IDs, local databases and network captures out of reports.

## Deployment model

DLight is designed for private home networks:

- The HTTP server binds to loopback (`127.0.0.1:8738`) by default.
- Binding to a non-loopback address requires `DLIGHT_PASSWORD` (at least 12 characters). Plain HTTP does not encrypt credentials; place a TLS reverse proxy in front of LAN access and do not expose DLight directly to the public Internet.
- Tailscale Serve mode (`-tailscale-serve` with `DLIGHT_TAILSCALE_LOGIN`) trusts the identity header supplied by Tailscale Serve on loopback and should only be used on a trusted single-user host without a generic forwarding proxy in front of it.
- WLED registration is restricted to private IPv4 addresses.
- Keep local SQLite databases, `.env` files, and any optional Govee API key files outside version control and readable only by the service account.
