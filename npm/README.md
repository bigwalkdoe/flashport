# flashport

Ephemeral localhost tunnels and live HTTP inspection MCP server for AI coding agents.

```bash
npx -y flashport
```

On install, the package downloads the matching `flashport` release binary for your platform and verifies its SHA-256 checksum against the release `checksums.txt`. If the download is skipped or fails, the wrapper falls back to `FLASHPORT_BIN`, a vendored binary, or `flashport` on your `PATH`.

Overrides:

- `FLASHPORT_BIN` — run this binary instead of the bundled one.
- `FLASHPORT_SKIP_DOWNLOAD=1` — skip the postinstall download.

See the main repository at <https://github.com/bigwalkdoe/flashport>.
