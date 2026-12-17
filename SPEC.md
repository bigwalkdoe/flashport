# FlashPort — Technical Specification

**Version:** 0.2.0  
**Status:** Draft / MVP Blueprint  
**Language:** Go 1.27+  
**Distribution:** Single Cross-Platform Binary (npx flashport, go install, MCPB bundles)  

---

## 1. Overview & Purpose

**FlashPort** is a zero-configuration, ephemeral localhost tunneling server built on the **Model Context Protocol (MCP)**. It enables AI coding agents (Cursor, Claude Desktop, Claude Code, Windsurf) to temporarily expose local development ports to either the public internet (for webhook testing) or a private zero-trust mesh network (for peer-to-peer previews), inspect live HTTP traffic in real time, replay failed requests, and automatically destroy tunnels after a strict Time-To-Live (TTL).

### Core Value Proposition
- **Eliminates Context Switching:** Developers never leave their IDE to manage `ngrok` terminals or copy-paste webhook payloads.
- **Ephemeral by Default:** Every tunnel self-destructs after a short TTL (default: 15 minutes), preventing forgotten open ports.
- **Hybrid Connectivity:** Supports both zero-signup public webhook tunnels and encrypted peer-to-peer (`tsnet`/WireGuard) sharing.

---

## 2. System Architecture

(See README and repo for current implementation notes.)

---

## 3. Functional Requirements & MCP Tool Definitions

### 3.1 `expose_local_port`
Opens an ephemeral tunnel pointing to `127.0.0.1:<port>`.

- Input: `port` (required), `mode` (`public`|`p2p`, default `public`), `ttl_minutes` (1..60, default 15), optional `max_requests`.
- Output: `tunnel_id`, `url`, `mode`, `expires_at`, related fields.

### 3.2 `inspect_traffic`
Retrieves captured HTTP requests/responses for a tunnel (`tunnel_id`, optional `limit`, `status_filter`).

### 3.3 `replay_request`
Re-sends a captured request (`tunnel_id`, `request_id`, optional `override_body`).

### 3.4 `list_tunnels`
Lists active tunnels.

### 3.5 `kill_tunnel`
Terminates a tunnel by id or `all`.

---

## 4. Tunnel Backend Specifications

### 4.1 Mode A: `public`
MVP implementation uses `cloudflared` quick tunnel subprocess to obtain a public URL, while FlashPort inspects and proxies to the local app.

### 4.2 Mode B: `p2p`
Uses `tailscale.com/tsnet` ephemeral nodes (requires `TS_AUTHKEY` / `FLASHPORT_TS_KEY`).

---

## 5. Security & Privacy Architecture
- Forward only to `127.0.0.1`/`::1` in normal operation.
- Redact sensitive headers in inspection output.
- Cap bodies and use bounded in-memory buffering.

---

## 6. Repository & Project Structure
Matches the layout in this repository (`cmd/flashport/`, `internal/`, `npm/`, `.goreleaser.yaml`).

---

## 7. Distribution
The `flashport` npm package (`npx -y flashport`), GoReleaser binaries, MCPB bundles, and `go install` (Homebrew tap optional).

---

## 8. MVP Milestones
As implemented in this MVP: proxy + MCP tools, public tunnel via cloudflared, p2p via tsnet, packaging files.
