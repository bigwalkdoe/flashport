# FlashPort MCP

Ephemeral, AI-agent-friendly localhost tunneling for MCP clients. Expose a local port, inspect and replay HTTP traffic, then auto-expire tunnels so you stay in your IDE.

## Getting Started

### Prerequisites
- Go 1.23+ (for building from source)
- [cloudflared](https://developers.cloudflare.com/cloudflare-one/connections/connect-apps/install-and-setup/installation/) on `PATH` for `mode: "public"` (quick tunnels)
- A Tailscale auth key (`TS_AUTHKEY` or `FLASHPORT_TS_KEY`) for `mode: "p2p"`

### Installation
```bash
# Run via npx (wrapper looks for a local/bundled binary or one on PATH)
npx -y flashport-mcp

# Or install with Go (recommended)
go install github.com/bigwalkdoe/flashport-mcp/cmd/flashport-mcp@latest
```

Prebuilt binaries are published on [GitHub Releases](https://github.com/bigwalkdoe/flashport-mcp/releases) (when available). If the `flashport-mcp` binary is not found, set `FLASHPORT_MCP_BIN` to its full path or install via `go install`.

**Homebrew (tap, optional):** if you publish a tap (e.g. `bigwalkdoe/homebrew-tap`) with a formula cask for `flashport-mcp`, users can run:
```bash
brew tap bigwalkdoe/tap
brew install flashport-mcp
```
(This repo’s `.goreleaser.yaml` can be extended with a Homebrew tap config when a tap repo is ready.)

### Usage
Add to your MCP client config (example: Cursor `.cursor/mcp.json` or Claude Desktop config):

```json
{
  "mcpServers": {
    "flashport": {
      "command": "npx",
      "args": ["-y", "flashport-mcp"],
      "env": {
        "TS_AUTHKEY": "tskey-auth-optional-for-p2p-mode"
      }
    }
  }
}
```

**Tools (MCP):**
- `expose_local_port` — open a tunnel to `127.0.0.1:<port>`. Defaults: `mode` = `public`, `ttl_minutes` = `15` (allowed 1–60). Optional `max_requests` (when set, must be ≥ 1; tunnel stops after that many inspected requests).
- `inspect_traffic` — list captured requests (`tunnel_id`, optional `limit`, `status_filter`: `all`|`errors_only`).
- `replay_request` — replay a captured request (`tunnel_id`, `request_id`, optional `override_body`).
- `list_tunnels` — list active tunnels.
- `kill_tunnel` — stop a tunnel by `tunnel_id`, or pass `"all"` to stop every active tunnel.

**Example (conceptual):**
```json
{ "name": "expose_local_port", "arguments": { "port": 3000, "mode": "public", "ttl_minutes": 15 } }
```

## Development

### Running tests
```bash
go test ./...
```
(Tests may be added; the MVP focuses on core proxy/tunnel flows.)

### Building
```bash
go build ./cmd/flashport-mcp
```

### Releasing
Releases are automated via GitHub Actions (`.github/workflows/release.yml`) when you push a version tag like `v0.1.0`:
```bash
git tag v0.1.0
git push origin v0.1.0
```
GoReleaser builds cross-platform binaries and publishes a GitHub Release (configured in `.goreleaser.yaml`). For a local dry run (no publish):
```bash
goreleaser release --snapshot --clean
```

### Contributing
Issues and pull requests are welcome. Please keep changes consistent with the existing Go layout under `cmd/` and `internal/`.

## Production / security notes (important for public use)
- **`mode: "public"`** uses `cloudflared` quick tunnels: your traffic is routed through Cloudflare’s tunnel infrastructure to reach your local app. Only use this for traffic you are comfortable exposing via that path (avoid highly sensitive data unless you understand the risks).
- **`mode: "p2p"`** uses Tailscale (`tsnet`) with an ephemeral node. Requires `TS_AUTHKEY` or `FLASHPORT_TS_KEY`. Prefer this for private sharing.
- **Inspection & privacy**: Captured requests/responses are held **in memory** (bounded ring buffer, limited entries). Request/response bodies are capped (truncated with a marker when exceeded). Sensitive headers (e.g. `Authorization`, `Cookie`, `Set-Cookie`, API-key headers) are **redacted** in inspection output. **Replay** sends the original captured headers/body as stored for replay purposes—treat replay as powerful and use carefully.
- **Forwarding scope**: Tunnels forward only to **`127.0.0.1`** on the specified port (not arbitrary hosts).
- **Limits & expiry**: `ttl_minutes` is clamped to **1–60** (default 15). Optional `max_requests` stops the tunnel after that many inspected requests. Use short TTLs and `max_requests` when exposing publicly.
- **External dependencies**: `public` requires `cloudflared` on `PATH`. `p2p` requires a valid Tailscale auth key in the environment.
- **Debug logging**: Set `FLASHPORT_MCP_DEBUG=1` to emit debug logs to **stderr** (stdout is reserved for MCP JSON-RPC). Do not enable verbose logging in untrusted/shared terminal capture unless you understand what may be logged.
- **No authentication on the tunnel URL itself** (public mode): anyone with the URL can reach your local service until the tunnel expires or is killed. Combine with app-level auth and short TTLs.

## License
MIT
