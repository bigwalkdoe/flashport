# WebSocket Tunneling — Design

## Intent
Support WebSocket upgrades through FlashPort tunnels with full bidirectional frame proxying.

## Approach
Detect `Upgrade: websocket` in ServeHTTP. Instead of buffering via httptest recorder (which breaks streaming), delegate to an `httputil.ReverseProxy` configured for WebSocket upgrades. Capture only the initial handshake request/response (best-effort) into the ring buffer.

## Design
- Add `isWebSocket(r)` helper.
- In `ServeHTTP`, if WS: run reverse proxy with `FlushInterval: -1`, director sets target host, then return after proxying. Capture handshake metadata (method/path/status) into ring.
- Non-WS path unchanged.

## Non-goals
- Frame-level inspection/replay of WS messages.