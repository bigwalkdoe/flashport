# Security Policy

## Supported versions

Security fixes are applied to the latest [GitHub Release](https://github.com/bigwalkdoe/flashport-mcp/releases) only.

## Reporting a vulnerability

Please **do not** open a public issue for security problems. Instead:

- Use GitHub's **private vulnerability reporting** from the **Security** tab of this repository, or
- Email `bigwalkdoe@gmail.com`.

Please include the affected version, reproduction steps, impact, and any suggested fix. We aim to acknowledge reports within 7 days.

## Security model notes

- Public tunnels (`mode: "public"`) return an unauthenticated URL unless you set `auth_token` on `expose_local_port`. Use short `ttl_minutes`, `max_requests`, and prefer `auth_token` or app-level auth.
- Private tunnels (`mode: "p2p"`) require a Tailscale auth key and are reachable only from your tailnet. Traffic is encrypted by WireGuard.
- The proxy forwards only to `127.0.0.1` on the requested port; it never forwards to arbitrary hosts.
- Captured traffic is held in a bounded in-memory buffer. Sensitive headers are redacted in inspection output, and replay reuses captured values — treat tool access as sensitive.
