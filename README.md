<div align="center">

# FlashPort

**Ephemeral localhost tunneling + live HTTP inspection for AI coding agents**

[![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8.svg)](https://go.dev)
[![License: Proprietary](https://img.shields.io/badge/License-Proprietary-blue.svg)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/bigwalkdoe/flashport/ci.yml?branch=main&label=CI)](https://github.com/bigwalkdoe/flashport/actions/workflows/ci.yml)
[![MCP Compatible](https://img.shields.io/badge/MCP-compatible-8A2BE2.svg)](https://modelcontextprotocol.io)

Expose a local dev server to the internet or a private tailnet, inspect and replay HTTP traffic, then auto-expire the tunnel, all from your IDE via MCP.

[Quickstart](#quickstart) • [MCP Setup](#mcp-server-setup) • [Tools](#tools) • [Production Notes](#production--security-notes)

</div>

MCP Registry: `mcp-name: io.github.bigwalkdoe/flashport`

---

## Why FlashPort?

When testing webhooks or sharing a WIP preview, you shouldn't have to leave your editor to juggle `ngrok` tabs or paste payloads by hand. **FlashPort** keeps the loop inside your AI coding agent:

- **Ephemeral by default**: tunnels auto-expire (TTL) and can be capped by request count.
- **Hybrid connectivity**: quick public tunnels (`cloudflared`) or private peer-to-peer via Tailscale (`tsnet`).
- **Live inspection**: capture requests/responses with sensitive headers redacted; bodies are size-limited and buffered in memory.
- **Replay**: resend a captured request (optionally overriding the body) to debug webhook handlers fast.
- **Agent-native**: runs as a stdio MCP server (`flashport`) with five focused tools.

---

## Quickstart

### Prerequisites
- **Go 1.27+** (to build/install from source)
- **`cloudflared`** on `PATH` for `mode: "public"` (Cloudflare quick tunnels)
- A Tailscale auth key (`TS_AUTHKEY` or `FLASHPORT_TS_KEY`) for `mode: "p2p"`

### Install

**npm (recommended):**
```bash
npx -y flashport
```

> The npm package downloads the matching release binary for your platform on install and verifies its checksum.

**Go:**
```bash
go install github.com/bigwalkdoe/flashport/cmd/flashport@latest
```

**Prebuilt binaries:** download the archive for your OS/arch from [GitHub Releases](https://github.com/bigwalkdoe/flashport/releases), extract it, and put `flashport` on your `PATH`.

### Build from source
```bash
git clone https://github.com/bigwalkdoe/flashport.git
cd flashport
go build ./cmd/flashport
```

---

## MCP Server Setup

FlashPort communicates over **stdio** (JSON-RPC). It speaks the MCP protocol revisions **2024-11-05 through 2026-07-28**: classic `initialize`-based negotiation for older revisions, and the stateless per-request `_meta` + `server/discover` flow for 2026-07-28.

### Example: Cursor (`.cursor/mcp.json`) or Claude Desktop

```json
{
  "mcpServers": {
    "flashport": {
      "command": "npx",
      "args": ["-y", "flashport"],
      "env": {
        "TS_AUTHKEY": "YOUR_TAILSCALE_AUTH_KEY"
      }
    }
  }
}
```

Using the standalone binary instead? Set `"command": "flashport"` with no `args`.

### Tools

| Tool | Purpose | Key arguments |
| :--- | :--- | :--- |
| `expose_local_port` | Open a tunnel to `127.0.0.1:<port>` | `port` (required); optional `mode` (`public` \| `p2p`, default `public`), `ttl_minutes` (1,60, default `15`), `max_requests` (≥1 when set), `auth_token` (optional shared secret required via `?token=`) |
| `inspect_traffic` | List captured HTTP requests for a tunnel | `tunnel_id` (required); optional `limit`, `status_filter` (`all` \| `errors_only`), `path_contains`, `method`, `search` |
| `replay_request` | Replay a captured request | `tunnel_id`, `request_id` (required); optional `override_body` |
| `list_tunnels` | List active tunnels |, |
| `kill_tunnel` | Stop a tunnel | `tunnel_id` or `"all"` |
| `save_tunnel_profile` | Save a named reusable tunnel profile | `name`, `port` (required); optional `mode`, `ttl_minutes`, `max_requests`, `auth_token` |
| `list_tunnel_profiles` | List saved tunnel profiles |, |
| `get_tunnel_profile` | Get a saved profile by name | `name` |
| `delete_tunnel_profile` | Delete a saved profile | `name` |
| `expose_from_profile` | Open a tunnel from a saved profile (optional overrides) | `name` (required); optional `ttl_minutes`, `max_requests`, `auth_token` |

---

## Production / security notes

- **`mode: "public"`** uses `cloudflared` quick tunnels: traffic is routed through Cloudflare's tunnel infrastructure to reach your local app. Use only for traffic you're comfortable exposing this way; avoid highly sensitive data unless you understand the risks.
- **`mode: "p2p"`** uses Tailscale (`tsnet`) with an ephemeral node. Requires `TS_AUTHKEY` or `FLASHPORT_TS_KEY`. The returned URL is `http://<node>.<tailnet>.ts.net` (or the node's tailnet IP when MagicDNS is unavailable); traffic is encrypted by WireGuard and never exposed publicly. Prefer this for private sharing.
- **Inspection & privacy**: Captured requests/responses are held **in memory** (bounded ring buffer). Bodies are capped/truncated when large. Sensitive headers (e.g. `Authorization`, `Cookie`, `Set-Cookie`, API-key headers) are **redacted** in inspection output. **Replay** reuses original captured headers/body for the replay call,use carefully.
- **Forwarding scope**: Tunnels forward only to **`127.0.0.1`** on the specified port.
- **Limits & expiry**: `ttl_minutes` must be between **1** and **60** (default 15); out-of-range values are rejected. Optional `max_requests` stops the tunnel after that many inspected requests. Use short TTLs and `max_requests` for public exposure.
- **Tunnel access control**: optional `auth_token` can be set on `expose_local_port`; the returned tunnel URL gets `?token=<value>` appended and the inspector rejects (401) requests without it. Strongly recommended for `mode: "public"`.
- **External dependencies**: `public` requires `cloudflared` on `PATH`. `p2p` requires a valid Tailscale auth key in the environment.
- **Debug logging**: Set `FLASHPORT_DEBUG=1` to emit debug logs to **stderr** (legacy `FLASHPORT_MCP_DEBUG` still works; stdout reserved for MCP JSON-RPC).
- **Public URLs**: anyone with the URL can reach your local service until the tunnel expires or is killed; if no `auth_token` was set, it stays open. Prefer setting `auth_token` (or app-level auth) and short TTLs.

---

## Development

### Running tests
```bash
go test ./...
go test -race ./...
```

### Building
```bash
go build ./cmd/flashport
```

### Releasing
Releases are automated via GitHub Actions (`.github/workflows/release.yml`) when you push a version tag like `v0.2.0`:
```bash
git tag v0.2.0
git push origin v0.2.0
```

GoReleaser builds cross-platform binaries and publishes a GitHub Release (see `.goreleaser.yaml`). The same workflow publishes the `flashport` npm package using the `NPM_TOKEN` repository secret (an npm token that can publish `flashport` and deprecate `flashport-mcp`), builds the per-platform MCPB bundles, and publishes them to the MCP Registry. For a local dry run (no publish):
```bash
goreleaser release --snapshot --clean
```

### Contributing
Issues and pull requests are welcome. Please keep changes consistent with the existing Go layout under `cmd/` and `internal/`. See [CONTRIBUTING.md](CONTRIBUTING.md).

---

## Migrating from `flashport-mcp`

- **MCP client configs:** replace `"command": "flashport-mcp"` with `"command": "flashport"`, or use `"command": "npx", "args": ["-y", "flashport"]`.
- **Go install:** the module moved to `github.com/bigwalkdoe/flashport`; use `go install github.com/bigwalkdoe/flashport/cmd/flashport@v0.2.0`. The old `github.com/bigwalkdoe/flashport-mcp` path no longer builds at `@latest`.
- **Saved profiles:** existing profiles are copied from `~/.config/flashport-mcp/profiles.json` (or the OS equivalent) to `~/.config/flashport/profiles.json` on first start. The old file is left in place.
- **Debug logging:** `FLASHPORT_MCP_DEBUG` still works; prefer `FLASHPORT_DEBUG`.
- **npm:** `flashport-mcp` is deprecated; install `flashport`.

---

## License

Proprietary. Copyright (c) 2026 bigwalkdoe. All rights reserved.
No use, copy, modify, distribute, or sublicense rights are granted except
under a commercial license agreement. Commercial licenses:
https://arcvanti-devtools.fly.dev/catalog/

## Commercial License

Evaluate locally. For supported/production use, get a commercial license at [Arcvanti Devtools](https://arcvanti-devtools.fly.dev/catalog/) — or get the [Bundle](https://arcvanti-devtools.fly.dev/catalog/) for all tools.

### Activate a license

```bash
export DEVTOOLS_LICENSE_KEY="your-license-key"
export DEVTOOLS_ENFORCE=1
flashport-mcp
```

License validation is opt-in. When `DEVTOOLS_ENFORCE=1`, `flashport-mcp` validates the key once at startup against the Arcvanti license server (`LICENSE_SERVER` overrides the default). When unset, no license check runs.

