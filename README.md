# FlashPort MCP

Ephemeral localhost tunneling + live HTTP inspection for AI coding agents. Expose a local dev server to the internet or a private tailnet, inspect and replay HTTP traffic, then auto-expire the tunnel — all from your IDE via MCP.

## Getting Started

### Prerequisites
- Go 1.27+ (to build/install from source)
- `cloudflared` on `PATH` for `mode: "public"` (Cloudflare quick tunnels)
- A Tailscale auth key (`TS_AUTHKEY` or `FLASHPORT_TS_KEY`) for `mode: "p2p"`

### Installation

**npx (recommended — published to npm as `flashport-mcp`):**
```bash
npx -y flashport-mcp
```

> The wrapper does not bundle the Go binary; it locates one on `PATH` or via `FLASHPORT_MCP_BIN`. Install the binary first (Go or prebuilt) or set `FLASHPORT_MCP_BIN` to its path.

**Go:**
```bash
go install github.com/bigwalkdoe/flashport-mcp/cmd/flashport-mcp@latest
```

**Prebuilt binaries:** download the archive for your OS/arch from [GitHub Releases](https://github.com/bigwalkdoe/flashport-mcp/releases), extract it, and put `flashport-mcp` on your `PATH`.

**Build from source:**
```bash
git clone https://github.com/bigwalkdoe/flashport-mcp.git
cd flashport-mcp
go build ./cmd/flashport-mcp
```

### Usage

FlashPort MCP runs as a stdio MCP server. Configure your client (e.g. Cursor / Claude Desktop):

```json
{
  "mcpServers": {
    "flashport": {
      "command": "npx",
      "args": ["-y", "flashport-mcp"],
      "env": { "TS_AUTHKEY": "YOUR_TAILSCALE_AUTH_KEY" }
    }
  }
}
```

Available tools: `expose_local_port`, `inspect_traffic`, `replay_request`, `list_tunnels`, `kill_tunnel`.

Example:
```json
{
  "name": "expose_local_port",
  "arguments": { "port": 3000, "mode": "public", "ttl_minutes": 15, "auth_token": "optional-shared-secret" }
}
```

Set `FLASHPORT_MCP_DEBUG=1` for debug logs on stderr.

## Development

### Running tests
```bash
go test ./...
go test -race ./...
```

### Building
```bash
go build ./cmd/flashport-mcp
```

### Releasing
Releases are automated via GitHub Actions (`.github/workflows/release.yml`) on `v*` tags:
```bash
git tag v0.1.0
git push origin v0.1.0
```

### Contributing
See CONTRIBUTING.md. Issues and pull requests are welcome. Please keep changes consistent with the existing Go layout under `cmd/` and `internal/`.

## License
MIT (see LICENSE)