---
name: flashport
description: Expose a local dev server to the internet or a private tailnet, inspect the live HTTP traffic it receives, and replay requests - through the FlashPort MCP server (expose_local_port, inspect_traffic, replay_request, list_tunnels, kill_tunnel, and saved tunnel profiles). Use when testing webhooks, sharing a WIP preview, or debugging what an external service actually sends to localhost.
---

# FlashPort

Ephemeral localhost tunneling + live HTTP inspection for AI coding agents. One way in: a **stdio MCP server** (`flashport`, or `npx -y flashport`). There is no agent-facing CLI workflow - drive it through the MCP tools.

## When to use it

- A webhook or external service needs to reach a dev server on your machine.
- The user wants to share a WIP preview without deploying.
- You need to see (and replay) the exact HTTP requests a tunnel receives.

Don't use it for general port scanning or for long-lived production ingress - tunnels are ephemeral by design.

## Quick start

```bash
npx -y flashport        # recommended; or: go install github.com/bigwalkdoe/flashport/cmd/flashport@latest
```

- `TS_AUTHKEY` (or `FLASHPORT_TS_KEY`) - required only for `mode: "p2p"` (Tailscale).
- `cloudflared` on `PATH` - required only for `mode: "public"` (Cloudflare quick tunnels).
- `FLASHPORT_DEBUG=1` - debug logs on stderr (legacy `FLASHPORT_MCP_DEBUG` still works).

Then expose a port:

```text
expose_local_port(port: 3000, mode: "public", ttl_minutes: 15, auth_token: "<secret>")
```

## The optimal loop

1. **Expose** - `expose_local_port` with the `port` your dev server listens on; pick `mode` (`public` for quick sharing, `p2p` for private), a short `ttl_minutes`, and `auth_token` for public tunnels.
2. **Hand the URL over** - the returned URL includes `?token=<value>` when `auth_token` was set.
3. **Inspect** - `inspect_traffic` with `tunnel_id`, filtering by `method`, `path_contains`, `status_filter: "errors_only"` or `search`.
4. **Replay** - `replay_request` with `tunnel_id` and `request_id` (optionally `override_body`) to debug a handler fast.
5. **Clean up** - `kill_tunnel` with the `tunnel_id` (or `"all"`) when done; tunnels also expire on TTL or `max_requests`.

## Rules of thumb

- Tunnels forward only to `127.0.0.1:<port>` - make sure the dev server is actually listening there.
- `ttl_minutes` must be between 1 and 60 (default 15); values outside that range are rejected. Set `max_requests` for public exposure.
- Public URLs are open to anyone who has them until expiry - set `auth_token` (or app auth) and short TTLs.
- Captured traffic lives in memory only; bodies are truncated and sensitive headers (`Authorization`, `Cookie`, API keys) are redacted in inspection output.
- Replay reuses the original captured headers and body - treat it as a real request, not a dry run.
- Prefer `p2p` for private sharing: WireGuard-encrypted, never publicly exposed.

## Command map

| Goal | MCP tool |
|---|---|
| Open a tunnel | `expose_local_port` |
| List captured requests | `inspect_traffic` |
| Replay a request | `replay_request` |
| List active tunnels | `list_tunnels` |
| Stop a tunnel | `kill_tunnel` |
| Save a reusable profile | `save_tunnel_profile` |
| List / get / delete profiles | `list_tunnel_profiles`, `get_tunnel_profile`, `delete_tunnel_profile` |
| Open from a profile | `expose_from_profile` |

## Troubleshooting

- **Public tunnel fails to start** - `cloudflared` is not on `PATH`; install it or use `mode: "p2p"`.
- **P2P tunnel fails to start** - no Tailscale auth key; set `TS_AUTHKEY` or `FLASHPORT_TS_KEY`.
- **Inspector returns 401** - the tunnel was created with `auth_token`; append `?token=<value>` to the URL.
- **Tunnel gone** - it hit its TTL or `max_requests`; open a new one.
- **Nothing reaches the app** - the server is not bound to `127.0.0.1` on that port, or the tunnel points at the wrong port.
- **Old config name** - the npm package `flashport-mcp` is deprecated; use `flashport`. Saved profiles migrate from `~/.config/flashport-mcp/profiles.json` automatically.

## For other agents

- **Cursor / Claude Desktop / generic stdio**: `{"mcpServers": {"flashport": {"command": "npx", "args": ["-y", "flashport"], "env": {"TS_AUTHKEY": "..."}}}}`; use `"command": "flashport"` with no args for the standalone binary.
