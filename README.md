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
- `expose_local_port` — open a tunnel to `127.0.0.1:<port>` (`mode`: `public`|`p2p`, `ttl_minutes` 1–60, optional `max_requests`)
- `inspect_traffic` — list captured requests (`tunnel_id`, `limit`, `status_filter`: `all`|`errors_only`)
- `replay_request` — replay a captured request (`tunnel_id`, `request_id`, optional `override_body`)
- `list_tunnels` — list active tunnels
- `kill_tunnel` — stop a tunnel (`tunnel_id` or `all`)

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

### Contributing
Issues and pull requests are welcome. Please keep changes consistent with the existing Go layout under `cmd/` and `internal/`.

## License
MIT
