# Persistent Tunnel Profiles — Design

## Intent
Let AI agents save named tunnel configurations (port, mode, TTL, max_requests, auth_token) to disk and reuse them, so recurring webhook/preview setups don't need re-specifying every time.

## Goals
- Save/list/get/delete named profiles to a JSON file under the user config dir.
- Start a tunnel from a saved profile (`expose_from_profile`).
- Cross-platform config path via `os.UserConfigDir()`.

## Non-goals
- Auto-restore tunnels on startup (ephemeral by design).
- Encryption of auth tokens (stored as plaintext in user config, consistent with env-based keys).

## Approaches considered
1. **File-based JSON profiles** (chosen) — simple, no deps, human-editable.
2. SQLite store — heavier, overkill for small config.

## Design
- `internal/config/profiles.go`: `Profile` struct mirroring `StartOptions` + `Name`; `Store` with `Load/Save/List/Get/Delete` against `profiles.json`.
- Config dir: `os.UserConfigDir()/flashport-mcp/`, created on first save.
- MCP tools registered in `internal/mcp/tools.go` and handled in `handlers.go`, using the manager's existing `StartTunnel`.
- `expose_from_profile` loads profile, applies overrides (optional ttl_minutes/max_requests/auth_token), starts tunnel.

## Calls made
- Storage location chosen as user config dir (standard, cross-platform).
- Auth token stored plaintext (consistent with existing env approach).