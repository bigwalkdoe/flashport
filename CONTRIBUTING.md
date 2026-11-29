# Contributing to FlashPort MCP

Thanks for your interest in contributing.

## Development setup
- Go 1.23+
- Clone the repo and run:
  ```bash
  go build ./...
  go test ./...
  ```

## Guidelines
- Keep changes consistent with the existing layout (`cmd/`, `internal/`).
- Prefer small, focused pull requests.
- For behavior changes, add or update tests when practical.
- Do not commit build artifacts or secrets.

## Reporting issues
Please include: OS, Go version, how you ran FlashPort MCP (npx/Go install), and steps to reproduce. For tunnel issues, note whether you used `public` (and if `cloudflared` is installed) or `p2p` (env vars set, without sharing secret values).
