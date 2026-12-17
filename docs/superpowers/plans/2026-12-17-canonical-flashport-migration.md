# Canonical FlashPort Migration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rename the project's canonical identity from `flashport-mcp` to `flashport` across code, releases, MCP metadata, npm, and docs, while preserving saved profiles and existing installs.

**Architecture:** Mechanical rename of the Go module, command, binary, and MCP identity; best-effort profile migration in `internal/config`; a dependency-free npm wrapper that downloads release archives; packaging, CI/release workflow, and docs updates; then external rollout (remote, tag, npm, registry) last.

**Tech Stack:** Go 1.27, GitHub Actions, GoReleaser v2, MCPB bundles, Node >=18 npm wrapper, MCP registry publisher.

**Spec:** `docs/superpowers/specs/2026-12-17-canonical-flashport-migration-design.md`

## Global Constraints

- Canonical name is `flashport` (module, command, binary, npm package, release assets); product name is **FlashPort**.
- Go module `github.com/bigwalkdoe/flashport`; command `cmd/flashport`; binary `flashport` (Windows `flashport.exe`).
- Release version is `v0.2.0`.
- MCP server identity is `flashport`; MCP registry entry `io.github.bigwalkdoe/flashport`; old `io.github.bigwalkdoe/flashport-mcp` entry is deprecated after rollout.
- npm package is `flashport`; Node >=18; zero runtime dependencies; postinstall failures warn and exit 0, never fail `npm install`.
- No `flashport-mcp` compatibility binary.
- Profiles migrate from the `flashport-mcp` config dir to `flashport`; never overwrite an existing new file; migration failure never crashes startup.
- `FLASHPORT_MCP_DEBUG` keeps working; `FLASHPORT_DEBUG` is documented.
- Historical specs (`docs/superpowers/specs/2026-12-01-*`) and existing tags/releases are untouched.
- `server.json` hashes stay provisional (64 zeros) until the release workflow regenerates them from uploaded `.mcpb` bundles.

## Review Focus

1. `npx -y flashport` when postinstall is skipped/offline or download fails: install must not fail; wrapper must use `FLASHPORT_BIN`, the vendored binary, or `flashport` on `PATH`, and explain when none exists. Tests: `install.test.js` skip cases, `cli.test.js` override and missing-binary cases.
2. Corrupt or tampered release archive: install must verify SHA-256 against `checksums.txt` and refuse to install. Tests: `sha256Hex`/`verifyChecksum`/`parseChecksums` in `install.test.js`.
3. Legacy and new profile files together, or a failed migration: the new file must win, the legacy file must be untouched, and startup must continue. Tests in `profiles_test.go`.
4. Windows platform: archive must be `.zip` and binary `flashport.exe`. Tests: `target`/`archiveName` for `win32` in `install.test.js`.
5. `server.json` placeholder hashes: the release workflow must regenerate them from the exact uploaded bundles before the MCP registry publish. Verified by the `mcpb -> mcp-registry` job dependency and `--write-server-json` call (no unit test).

---

### Task 1: Rename module, command, and MCP identity to `flashport`

**Files:**
- Modify: `go.mod`
- Modify: `internal/mcp/handlers.go`, `internal/mcp/handlers_test.go`
- Modify: `internal/tunnel/manager.go`, `internal/tunnel/manager_test.go`, `internal/tunnel/public_tunnel.go`, `internal/tunnel/p2p_tailscale.go`
- Rename: `cmd/flashport-mcp/main.go` → `cmd/flashport/main.go`, `cmd/flashport-mcp/main_test.go` → `cmd/flashport/main_test.go`
- Modify: `cmd/flashport/main.go`, `cmd/flashport/main_test.go`

**Interfaces:**
- Produces: `debugEnabled() bool` in `cmd/flashport/main.go`; MCP `serverInfo.name` and `server/discover` server-info name `"flashport"`; instructions string `"FlashPort exposes ephemeral localhost tunnels with live HTTP inspection and replay over MCP tools."`

- [ ] **Step 1: Perform the mechanical module and command rename**

```bash
go mod edit -module github.com/bigwalkdoe/flashport
git mv cmd/flashport-mcp cmd/flashport
grep -rl 'github.com/bigwalkdoe/flashport-mcp' --include='*.go' . | xargs sed -i 's#github.com/bigwalkdoe/flashport-mcp#github.com/bigwalkdoe/flashport#g'
go build ./...
gofmt -l .
```

Expected: build succeeds; `gofmt -l .` prints nothing.

- [ ] **Step 2: Write the failing identity and debug-env tests**

In `cmd/flashport/main_test.go`, update the discover assertion from `"flashport-mcp"` to `"flashport"`, add the initialize name assertion, add the instructions assertion, and add `TestDebugEnabled`:

```go
func TestHandleRequestInitialize(t *testing.T) {
	// existing setup/assertions unchanged
	si, ok := result["serverInfo"].(map[string]interface{})
	if !ok {
		t.Fatalf("serverInfo has type %T", result["serverInfo"])
	}
	if si["name"] != "flashport" {
		t.Errorf("serverInfo.name = %v, want flashport", si["name"])
	}
}

func TestDebugEnabled(t *testing.T) {
	t.Setenv("FLASHPORT_DEBUG", "")
	t.Setenv("FLASHPORT_MCP_DEBUG", "")
	if debugEnabled() {
		t.Error("debugEnabled() = true with both env vars empty")
	}
	t.Setenv("FLASHPORT_MCP_DEBUG", "1")
	if !debugEnabled() {
		t.Error("legacy FLASHPORT_MCP_DEBUG did not enable debug")
	}
	t.Setenv("FLASHPORT_DEBUG", "1")
	if !debugEnabled() {
		t.Error("FLASHPORT_DEBUG did not enable debug")
	}
}
```

In the discover test, keep the existing `serverInfo` name check but expect `"flashport"`, and add:

```go
const wantInstructions = "FlashPort exposes ephemeral localhost tunnels with live HTTP inspection and replay over MCP tools."
if result["instructions"] != wantInstructions {
	t.Errorf("instructions = %v, want %q", result["instructions"], wantInstructions)
}
```

- [ ] **Step 3: Run the command tests to verify they fail**

Run: `go test ./cmd/flashport`
Expected: FAIL — `undefined: debugEnabled`, and name/instructions assertions fail.

- [ ] **Step 4: Implement the identity and debug-env changes in `cmd/flashport/main.go`**

Add `debugEnabled` and use it in `debugLogf`:

```go
func debugEnabled() bool {
	return os.Getenv("FLASHPORT_DEBUG") != "" || os.Getenv("FLASHPORT_MCP_DEBUG") != ""
}

func debugLogf(format string, args ...any) {
	if !debugEnabled() {
		return
	}
	fmt.Fprintf(os.Stderr, "flashport debug: "+format+"\n", args...)
}
```

Change the read error prefix to `"flashport: read error:"`. Change both server-info names (in `initialize` and `server/discover`) to `"flashport"`. Change `instructions` to the exact string asserted above.

- [ ] **Step 5: Run the full Go verification**

Run: `gofmt -l . && go vet ./... && go test ./...`
Expected: no output from `gofmt -l .`; vet and all tests pass.

- [ ] **Step 6: Commit**

```bash
git add -A go.mod cmd internal
git commit -m "refactor: rename module, command, and MCP identity to flashport"
```

---

### Task 2: Migrate saved profiles to the `flashport` config directory

**Files:**
- Modify: `internal/config/profiles.go`
- Modify: `internal/config/profiles_test.go`

**Interfaces:**
- Produces: `NewStore()` uses `<os.UserConfigDir()>/flashport/profiles.json`; `func migrateLegacyProfiles(configDir, newPath string) error` copies `<configDir>/flashport-mcp/profiles.json` when `newPath` is absent.

- [ ] **Step 1: Write the failing profile migration tests**

Add to `internal/config/profiles_test.go`:

```go
func testConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	cfg, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(cfg, dir) {
		t.Fatalf("config dir %q not under temp dir %q", cfg, dir)
	}
	return cfg
}

func TestNewStoreMigratesLegacyProfiles(t *testing.T) {
	cfg := testConfigDir(t)
	legacyDir := filepath.Join(cfg, "flashport-mcp")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"profiles":[{"name":"hook","port":3000,"mode":"public","ttl_minutes":15}]}`
	if err := os.WriteFile(filepath.Join(legacyDir, "profiles.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(cfg, "flashport", "profiles.json"); st.path != want {
		t.Fatalf("path = %q, want %q", st.path, want)
	}
	got, err := os.ReadFile(st.path)
	if err != nil {
		t.Fatalf("new profiles file not created: %v", err)
	}
	if string(got) != legacy {
		t.Errorf("migrated content = %q, want %q", got, legacy)
	}
	list, err := st.List()
	if err != nil || len(list) != 1 || list[0].Name != "hook" {
		t.Fatalf("list after migration = %+v, %v", list, err)
	}
}

func TestNewStoreDoesNotOverwriteExistingProfiles(t *testing.T) {
	cfg := testConfigDir(t)
	if err := os.MkdirAll(filepath.Join(cfg, "flashport-mcp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "flashport-mcp", "profiles.json"), []byte(`{"profiles":[{"name":"old","port":1,"mode":"public","ttl_minutes":15}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(cfg, "flashport"), 0o755); err != nil {
		t.Fatal(err)
	}
	existing := `{"profiles":[{"name":"new","port":2,"mode":"public","ttl_minutes":15}]}`
	newPath := filepath.Join(cfg, "flashport", "profiles.json")
	if err := os.WriteFile(newPath, []byte(existing), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(st.path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != existing {
		t.Errorf("existing new file was overwritten: %q", got)
	}
}

func TestNewStoreSurvivesMigrationFailure(t *testing.T) {
	cfg := testConfigDir(t)
	if err := os.MkdirAll(filepath.Join(cfg, "flashport-mcp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "flashport-mcp", "profiles.json"), []byte(`{"profiles":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// A file where the new config directory should be makes MkdirAll fail.
	if err := os.WriteFile(filepath.Join(cfg, "flashport"), []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore()
	if err != nil {
		t.Fatalf("NewStore returned error after migration failure: %v", err)
	}
	if want := filepath.Join(cfg, "flashport", "profiles.json"); st.path != want {
		t.Errorf("path = %q, want %q", st.path, want)
	}
}
```

Add `"strings"` to the test imports.

- [ ] **Step 2: Run the config tests to verify they fail**

Run: `go test ./internal/config`
Expected: FAIL — new path/migration assertions fail.

- [ ] **Step 3: Implement `NewStore` path and migration in `internal/config/profiles.go`**

In `NewStore`, change the path and call the migration helper:

```go
p := filepath.Join(dir, "flashport", "profiles.json")
_ = migrateLegacyProfiles(dir, p)
return &Store{path: p}, nil
```

Add:

```go
// migrateLegacyProfiles copies profiles from the pre-rename config directory
// when the new file does not exist yet. Best effort: failures leave the new
// path in use without touching the legacy file.
func migrateLegacyProfiles(configDir, newPath string) error {
	if _, err := os.Stat(newPath); err == nil {
		return nil
	}
	legacyPath := filepath.Join(configDir, "flashport-mcp", "profiles.json")
	data, err := os.ReadFile(legacyPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(newPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(newPath, data, 0o600)
}
```

- [ ] **Step 4: Run the Go verification**

Run: `gofmt -l . && go vet ./... && go test ./...`
Expected: all pass; `gofmt -l .` empty.

- [ ] **Step 5: Commit**

```bash
git add internal/config
git commit -m "feat: migrate profiles to flashport config directory"
```

---

### Task 3: Rename packaging and registry metadata

**Files:**
- Modify: `.goreleaser.yaml`, `Dockerfile`, `.gitignore`, `.gitleaks.toml`
- Modify: `scripts/build-mcpb.sh`, `server.json`
- Modify: `.github/workflows/release.yml`

**Interfaces:**
- Produces: release archives `flashport_<version>_<os>_<arch>.tar.gz|zip`; MCPB bundles `flashport_<version>_<os>_<arch>.mcpb`; `server.json` name `io.github.bigwalkdoe/flashport`; `scripts/build-mcpb.sh` sets both `j.version` and `packages[]`.

- [ ] **Step 1: Update GoReleaser, Docker, ignore, and gitleaks**

`.goreleaser.yaml`: replace `project_name: flashport-mcp` → `project_name: flashport`; build `id: flashport-mcp` → `id: flashport`; `main: ./cmd/flashport-mcp` → `main: ./cmd/flashport`; `binary: flashport-mcp` → `binary: flashport`.

`Dockerfile`: build `-o /out/flashport ./cmd/flashport`; copy `/out/flashport` to `/usr/local/bin/flashport`; `CMD ["flashport"]`.

`.gitignore`: replace the four old binary lines with:

```
/flashport
/flashport.exe
/cmd/flashport/flashport
/cmd/flashport/flashport.exe
```

`.gitleaks.toml`: comment becomes `# Gitleaks configuration for flashport`.

- [ ] **Step 2: Update `scripts/build-mcpb.sh`**

- Header comment: `Build per-platform MCP Bundle (.mcpb) files for flashport`.
- `NAME="io.github.bigwalkdoe/flashport"`, `REPO="https://github.com/bigwalkdoe/flashport"`.
- Archive lookup: `find "$xdir" -maxdepth 2 -type f \( -name 'flashport' -o -name 'flashport.exe' \) | head -1`; error text `no flashport binary found in $file`.
- Manifest `display_name`: `"FlashPort"` (keep `"name": "$NAME"`).
- Pack output and echo: `flashport_${VERSION}_${os}.mcpb`.
- Six `build_one` calls: binary args `flashport` / `flashport.exe`; archive args `flashport_${VERSION}_linux_amd64.tar.gz`, `..._linux_arm64.tar.gz`, `..._darwin_amd64.tar.gz`, `..._darwin_arm64.tar.gz`, `..._windows_amd64.zip`, `..._windows_arm64.zip`.
- Node rewrite block: `const file = \`flashport_${VERSION}_${p}.mcpb\`;` and add `j.version = VERSION;` before `j.packages = packages;`.

- [ ] **Step 3: Update `server.json`**

Set `"name": "io.github.bigwalkdoe/flashport"`, `repository.url` to `https://github.com/bigwalkdoe/flashport`, and `"version": "0.2.0"`. Update every package entry to `"version": "0.2.0"` and identifiers:

```
https://github.com/bigwalkdoe/flashport/releases/download/v0.2.0/flashport_0.2.0_linux_amd64.mcpb
https://github.com/bigwalkdoe/flashport/releases/download/v0.2.0/flashport_0.2.0_linux_arm64.mcpb
https://github.com/bigwalkdoe/flashport/releases/download/v0.2.0/flashport_0.2.0_darwin_amd64.mcpb
https://github.com/bigwalkdoe/flashport/releases/download/v0.2.0/flashport_0.2.0_darwin_arm64.mcpb
https://github.com/bigwalkdoe/flashport/releases/download/v0.2.0/flashport_0.2.0_windows_amd64.mcpb
https://github.com/bigwalkdoe/flashport/releases/download/v0.2.0/flashport_0.2.0_windows_arm64.mcpb
```

Set each `fileSha256` to 64 zeros (`0000...`); the release workflow regenerates them from the uploaded bundles before registry publish.

- [ ] **Step 4: Update the release workflow archive pattern**

In `.github/workflows/release.yml`, change `--pattern "flashport-mcp_${version}_*"` to `--pattern "flashport_${version}_*"`.

- [ ] **Step 5: Verify packaging metadata**

```bash
bash -n scripts/build-mcpb.sh
python3 -c 'import json; json.load(open("server.json"))'
grep -n 'flashport-mcp' .goreleaser.yaml Dockerfile .gitignore .gitleaks.toml scripts/build-mcpb.sh server.json
actionlint .github/workflows/release.yml
go test ./...
```

Expected: `bash -n` and JSON parse succeed; `grep` finds nothing; `actionlint` and tests pass.

- [ ] **Step 6: Commit**

```bash
git add .goreleaser.yaml Dockerfile .gitignore .gitleaks.toml scripts/build-mcpb.sh server.json .github/workflows/release.yml
git commit -m "chore: rename release and registry packaging to flashport"
```

---

### Task 4: Add the `flashport` npm wrapper package

**Files:**
- Create: `npm/package.json`
- Create: `npm/scripts/install.js`
- Create: `npm/bin/flashport.js`
- Create: `npm/test/install.test.js`, `npm/test/cli.test.js`
- Create: `npm/README.md`

**Interfaces:**
- Produces from `npm/scripts/install.js`: `target(platform, arch) -> { os, goarch, ext, binary }`, `archiveName(version, platform, arch) -> string`, `sha256Hex(buffer) -> string`, `verifyChecksum(buffer, expectedHex) -> boolean`, `parseChecksums(text) -> Map<string, string>`, `findBinary(root, platform) -> string | null`, `install() -> Promise<{ skipped?: true, installed?: true, path?: string }>`.

- [ ] **Step 1: Create `npm/package.json`**

```json
{
  "name": "flashport",
  "version": "0.2.0",
  "description": "Ephemeral localhost tunnels and live HTTP inspection MCP server for AI coding agents",
  "license": "MIT",
  "repository": { "type": "git", "url": "git+https://github.com/bigwalkdoe/flashport.git" },
  "homepage": "https://github.com/bigwalkdoe/flashport#readme",
  "bugs": { "url": "https://github.com/bigwalkdoe/flashport/issues" },
  "bin": { "flashport": "bin/flashport.js" },
  "files": ["bin", "scripts", "README.md"],
  "scripts": { "postinstall": "node scripts/install.js", "test": "node --test" },
  "engines": { "node": ">=18" },
  "mcpName": "io.github.bigwalkdoe/flashport"
}
```

- [ ] **Step 2: Write the failing npm tests**

Create `npm/test/install.test.js`:

```js
const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const {
  archiveName,
  findBinary,
  install,
  parseChecksums,
  sha256Hex,
  target,
  verifyChecksum,
} = require("../scripts/install.js");

const ABC_SHA = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad";

test("target maps supported platforms and architectures", () => {
  assert.deepEqual(target("linux", "x64"), { os: "linux", goarch: "amd64", ext: "tar.gz", binary: "flashport" });
  assert.deepEqual(target("darwin", "arm64"), { os: "darwin", goarch: "arm64", ext: "tar.gz", binary: "flashport" });
  assert.deepEqual(target("win32", "x64"), { os: "windows", goarch: "amd64", ext: "zip", binary: "flashport.exe" });
  assert.throws(() => target("freebsd", "x64"), /unsupported platform/);
  assert.throws(() => target("linux", "ia32"), /unsupported arch/);
});

test("archiveName builds GoReleaser asset names", () => {
  assert.equal(archiveName("0.2.0", "linux", "x64"), "flashport_0.2.0_linux_amd64.tar.gz");
  assert.equal(archiveName("0.2.0", "win32", "arm64"), "flashport_0.2.0_windows_arm64.zip");
});

test("parseChecksums reads hash and filename pairs", () => {
  const map = parseChecksums(`${ABC_SHA}  flashport_0.2.0_linux_amd64.tar.gz\n${"0".repeat(64)} *flashport_0.2.0_windows_amd64.zip\r\n`);
  assert.equal(map.get("flashport_0.2.0_linux_amd64.tar.gz"), ABC_SHA);
  assert.equal(map.get("flashport_0.2.0_windows_amd64.zip"), "0".repeat(64));
});

test("sha256Hex and verifyChecksum detect matches and mismatches", () => {
  const buf = Buffer.from("abc");
  assert.equal(sha256Hex(buf), ABC_SHA);
  assert.equal(verifyChecksum(buf, ABC_SHA), true);
  assert.equal(verifyChecksum(buf, "0".repeat(64)), false);
});

test("findBinary locates a nested platform binary", () => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), "flashport-find-"));
  try {
    const nested = path.join(root, "a", "b");
    fs.mkdirSync(nested, { recursive: true });
    const winBin = path.join(nested, "flashport.exe");
    fs.writeFileSync(winBin, "");
    assert.equal(findBinary(root, "win32"), winBin);
    assert.equal(findBinary(root, "linux"), null);
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
});

test("install skips when FLASHPORT_SKIP_DOWNLOAD=1", async () => {
  const prev = process.env.FLASHPORT_SKIP_DOWNLOAD;
  process.env.FLASHPORT_SKIP_DOWNLOAD = "1";
  try {
    assert.deepEqual(await install(), { skipped: true });
  } finally {
    if (prev === undefined) delete process.env.FLASHPORT_SKIP_DOWNLOAD;
    else process.env.FLASHPORT_SKIP_DOWNLOAD = prev;
  }
});

test("install skips when FLASHPORT_BIN is set", async () => {
  const prevSkip = process.env.FLASHPORT_SKIP_DOWNLOAD;
  const prevBin = process.env.FLASHPORT_BIN;
  delete process.env.FLASHPORT_SKIP_DOWNLOAD;
  process.env.FLASHPORT_BIN = "/custom/flashport";
  try {
    assert.deepEqual(await install(), { skipped: true });
  } finally {
    if (prevSkip === undefined) delete process.env.FLASHPORT_SKIP_DOWNLOAD;
    else process.env.FLASHPORT_SKIP_DOWNLOAD = prevSkip;
    if (prevBin === undefined) delete process.env.FLASHPORT_BIN;
    else process.env.FLASHPORT_BIN = prevBin;
  }
});
```

Create `npm/test/cli.test.js`:

```js
const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { spawnSync } = require("node:child_process");

const wrapper = path.join(__dirname, "..", "bin", "flashport.js");

test("wrapper runs FLASHPORT_BIN and forwards args and exit code", { skip: process.platform === "win32" }, () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "flashport-cli-"));
  try {
    const fake = path.join(dir, "fake-flashport");
    fs.writeFileSync(fake, '#!/usr/bin/env node\nprocess.stdout.write(JSON.stringify(process.argv.slice(2)));\nprocess.exit(7);\n', { mode: 0o755 });
    const res = spawnSync(process.execPath, [wrapper, "alpha", "beta"], {
      encoding: "utf8",
      env: { ...process.env, FLASHPORT_BIN: fake },
    });
    assert.equal(res.status, 7);
    assert.equal(res.stdout, '["alpha","beta"]');
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

test("wrapper explains how to install when no binary is found", { skip: process.platform === "win32" }, () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "flashport-cli-"));
  try {
    const pkgBin = path.join(dir, "bin");
    fs.mkdirSync(pkgBin);
    fs.copyFileSync(wrapper, path.join(pkgBin, "flashport.js"));
    const emptyPath = path.join(dir, "empty-path");
    fs.mkdirSync(emptyPath);
    const res = spawnSync(process.execPath, [path.join(pkgBin, "flashport.js")], {
      encoding: "utf8",
      env: { ...process.env, FLASHPORT_BIN: "", PATH: emptyPath },
    });
    assert.equal(res.status, 1);
    assert.match(res.stderr, /binary not found/);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});
```

- [ ] **Step 3: Run the npm tests to verify they fail**

Run: `cd npm && npm test`
Expected: FAIL — `../scripts/install.js` and `bin/flashport.js` do not exist.

- [ ] **Step 4: Implement `npm/scripts/install.js`**

Use Node built-ins only (`node:crypto`, `node:fs`, `node:os`, `node:path`, `node:child_process`). Constants: `REPO = "bigwalkdoe/flashport"`, `RELEASE_BASE = \`https://github.com/${REPO}/releases/download\``, platform map `{ linux: "linux", darwin: "darwin", win32: "windows" }`, arch map `{ x64: "amd64", arm64: "arm64" }`.

- `target(platform, arch)` validates both maps and returns `{ os, goarch, ext: os === "windows" ? "zip" : "tar.gz", binary: os === "windows" ? "flashport.exe" : "flashport" }`; throw `unsupported platform: <p>` / `unsupported arch: <a>`.
- `archiveName(version, platform, arch)` returns `flashport_${version}_${t.os}_${t.goarch}.${t.ext}`.
- `sha256Hex(buf)` uses `crypto.createHash("sha256").update(buf).digest("hex")`.
- `verifyChecksum(buf, expectedHex)` compares lowercase hex.
- `parseChecksums(text)` splits lines, matches `/^([0-9a-f]{64})\s+\*?(.+)$/` (case-insensitive hash, trim `\r`), returns a `Map` of filename → lowercase hash.
- `findBinary(root, platform)` recursively walks with `fs.readdirSync(dir, { withFileTypes: true })` and returns the first file named `flashport.exe` when `platform === "win32"`, otherwise `flashport`, or `null`.
- `install()`:
  - Return `{ skipped: true }` if `process.env.FLASHPORT_BIN` or `process.env.FLASHPORT_SKIP_DOWNLOAD === "1"`.
  - Read version from `require("../package.json").version`; resolve target for `process.platform`/`process.arch`.
  - Vendor dir `path.join(__dirname, "..", "vendor")`, binary path `path.join(vendor, t.binary)`, marker `path.join(vendor, ".version")`. If both exist and marker.trim() === version, return `{ skipped: true }`.
  - Fetch archive from `${RELEASE_BASE}/v${version}/${archiveName(...)}` and checksums from `${RELEASE_BASE}/v${version}/checksums.txt` with `fetch`; throw if `!res.ok`.
  - Look up the archive name in parsed checksums; throw if missing; throw on `!verifyChecksum(archive, expected)`.
  - Create temp dir with `fs.mkdtempSync(path.join(os.tmpdir(), "flashport-"))`, write archive, extract with `execFileSync("tar", [t.ext === "zip" ? "-xf" : "-xzf", archivePath, "-C", tmpDir])`, locate binary with `findBinary`, copy to vendor binary, `fs.chmodSync(vendorBin, 0o755)`, write marker, return `{ installed: true, path: vendorBin }`. Remove the temp dir in `finally`.
  - Main guard `if (require.main === module)`: call `install().catch(err => { console.warn("[flashport] could not download the binary: " + err.message); console.warn("[flashport] Install it with \`go install github.com/bigwalkdoe/flashport/cmd/flashport@latest\`, download a release from https://github.com/bigwalkdoe/flashport/releases, or set FLASHPORT_BIN."); })` — exit 0 (do not set `process.exitCode`).
- Export all functions with `module.exports`.

- [ ] **Step 5: Implement `npm/bin/flashport.js`**

Add `#!/usr/bin/env node` and `chmod +x npm/bin/flashport.js`:

- Build candidates in order: `FLASHPORT_BIN` when non-empty; `path.join(__dirname, "..", "vendor", process.platform === "win32" ? "flashport.exe" : "flashport")` when it exists; `"flashport"`.
- Spawn the current candidate with `process.argv.slice(2)` and `{ stdio: "inherit" }`. On `error` with `code === "ENOENT"`, try the next candidate; on other errors print `flashport: failed to start ...` and exit 1.
- On spawn, forward `SIGINT` and `SIGTERM` to the child. On child exit, `process.exit(code ?? 1)`; if it exited by signal, re-signal self (`process.kill(process.pid, signal)`).
- When candidates are exhausted, print `flashport: binary not found. Install it with \`go install github.com/bigwalkdoe/flashport/cmd/flashport@latest\`, download a release from https://github.com/bigwalkdoe/flashport/releases, or set FLASHPORT_BIN.` to stderr and exit 1.

- [ ] **Step 6: Create `npm/README.md`**

Short package README: title `flashport`, one-line description, `npx -y flashport`, note that install downloads the matching release binary and verifies its checksum, `FLASHPORT_BIN` / `FLASHPORT_SKIP_DOWNLOAD=1` overrides, link to `https://github.com/bigwalkdoe/flashport`.

- [ ] **Step 7: Run the npm tests and package check**

Run: `cd npm && npm test && npm pack --dry-run`
Expected: all tests pass; pack lists `README.md`, `bin/flashport.js`, `package.json`, `scripts/install.js` (no `test/`).

- [ ] **Step 8: Commit**

```bash
git add npm
git commit -m "feat(npm): add flashport wrapper package"
```

---

### Task 5: Test the npm wrapper in CI

**Files:**
- Modify: `.github/workflows/ci.yml`

- [ ] **Step 1: Add Node setup and npm test steps to the CI test job**

Add after the Go test step (or before it) in the `test` job:

```yaml
      - uses: actions/setup-node@v5
        with:
          node-version: "20"
      - name: Test npm wrapper
        working-directory: npm
        run: |
          npm test
          npm pack --dry-run
```

- [ ] **Step 2: Verify the workflow and local npm checks**

Run:

```bash
actionlint .github/workflows/ci.yml
cd npm && npm test && npm pack --dry-run
```

Expected: `actionlint` clean; tests pass; pack lists only package files.

- [ ] **Step 3: Commit**

```bash
git add .github/workflows/ci.yml
git commit -m "ci: test the flashport npm wrapper"
```

---

### Task 6: Publish and deprecate npm packages from the release workflow

**Files:**
- Modify: `.github/workflows/release.yml`

- [ ] **Step 1: Add the `npm` job after `goreleaser`**

```yaml
  npm:
    runs-on: ubuntu-latest
    needs: goreleaser
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-node@v5
        with:
          node-version: "20"
          registry-url: "https://registry.npmjs.org"
      - name: Set version from tag
        working-directory: npm
        run: npm pkg set version="${GITHUB_REF_NAME#v}"
      - name: Publish to npm
        working-directory: npm
        env:
          NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}
        run: npm publish --access public
      - name: Deprecate legacy flashport-mcp package
        continue-on-error: true
        env:
          NODE_AUTH_TOKEN: ${{ secrets.NPM_TOKEN }}
        run: npm deprecate flashport-mcp "Renamed to flashport. Use: npx -y flashport"
```

Keep `mcpb` and `mcp-registry` unchanged; `npm` is independent of them and only needs the `goreleaser` archives.

- [ ] **Step 2: Verify the workflow**

Run: `actionlint .github/workflows/release.yml`
Expected: clean.

- [ ] **Step 3: Commit**

```bash
git add .github/workflows/release.yml
git commit -m "ci(release): publish flashport to npm and deprecate flashport-mcp"
```

---

### Task 7: Update docs and metadata

**Files:**
- Modify: `README.md`, `SPEC.md`, `CONTRIBUTING.md`, `SECURITY.md`
- Modify: `.github/ISSUE_TEMPLATE/bug_report.md`, `.github/ISSUE_TEMPLATE/feature_request.md`
- Update (not committed): `docs/codebase-notes.md`

- [ ] **Step 1: Update `README.md`**

- Title `# FlashPort`; remove the `(`flashport-mcp`)` suffix.
- CI badge URLs and links: `bigwalkdoe/flashport-mcp` → `bigwalkdoe/flashport`.
- Registry line: `MCP Registry: \`mcp-name: io.github.bigwalkdoe/flashport\``.
- "Why FlashPort MCP?" → "Why FlashPort?"; "**FlashPort MCP**" → "**FlashPort**"; server reference `(\`flashport-mcp\`)` → `(\`flashport\`)`.
- Install section, in this order:

```markdown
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
```

- MCP config example: use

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

and note the binary alternative: `"command": "flashport"` (no args).

- Debug logging: `Set FLASHPORT_DEBUG=1` (legacy `FLASHPORT_MCP_DEBUG` still works).
- Building section: `go build ./cmd/flashport`.
- Releasing section: add that the release workflow publishes `flashport` to npm using the `NPM_TOKEN` repository secret (an npm token that can publish `flashport` and deprecate `flashport-mcp`), and publishes the MCPB bundles to the MCP registry.
- Add a migration section:

```markdown
## Migrating from `flashport-mcp`

- **MCP client configs:** replace `"command": "flashport-mcp"` with `"command": "flashport"`, or use `"command": "npx", "args": ["-y", "flashport"]`.
- **Go install:** the module moved to `github.com/bigwalkdoe/flashport`; use `go install github.com/bigwalkdoe/flashport/cmd/flashport@v0.2.0`. The old `github.com/bigwalkdoe/flashport-mcp` path no longer builds at `@latest`.
- **Saved profiles:** existing profiles are copied from `~/.config/flashport-mcp/profiles.json` (or the OS equivalent) to `~/.config/flashport/profiles.json` on first start. The old file is left in place.
- **Debug logging:** `FLASHPORT_MCP_DEBUG` still works; prefer `FLASHPORT_DEBUG`.
- **npm:** `flashport-mcp` is deprecated; install `flashport`.
```

- Collapse the duplicated `## License` section into one heading containing both the MIT line and the Arcvanti Devtools CTA.

- [ ] **Step 2: Update `SPEC.md`**

Title `# FlashPort — Technical Specification`; version `0.2.0`; distribution line `Single Cross-Platform Binary (npx flashport, go install, MCPB bundles)`; prose uses **FlashPort** instead of **FlashPort MCP**; repository layout mentions `npm/` and `cmd/flashport`; distribution section mentions the `flashport` npm package, GoReleaser binaries, and MCPB bundles.

- [ ] **Step 3: Update `CONTRIBUTING.md`, `SECURITY.md`, and issue templates**

- `CONTRIBUTING.md`: `# Contributing to FlashPort`; Go `1.27+`; "how you ran FlashPort (npx / Go install)".
- `SECURITY.md`: release link `https://github.com/bigwalkdoe/flashport/releases`.
- `bug_report.md`: `about: Report a problem with FlashPort`; `- How you run FlashPort (npx / go install / prebuilt binary):`.
- `feature_request.md`: `about: Suggest an idea for FlashPort`.

- [ ] **Step 4: Update local `docs/codebase-notes.md`**

Replace the module path, command path, config dir, build/install/run examples, and npm wrapper description with the `flashport` equivalents. This file is gitignored, so it is not committed.

- [ ] **Step 5: Verify docs**

```bash
grep -rn 'flashport-mcp\|FlashPort MCP' --exclude-dir=.git --exclude=go.sum .
```

Expected remaining matches only in: `README.md` migration section, historical `docs/superpowers/specs/2026-12-01-*`, the migration design/plan under `docs/superpowers/`, and the npm deprecation step in `.github/workflows/release.yml`.

- [ ] **Step 6: Commit**

```bash
git add README.md SPEC.md CONTRIBUTING.md SECURITY.md .github/ISSUE_TEMPLATE
git commit -m "docs: update user-facing docs for canonical flashport"
```

---

### Task 8: Rollout and external verification

**Files:** none.

- [ ] **Step 1: Point the local remote and GitHub homepage at the new name**

```bash
git remote set-url origin git@github.com:bigwalkdoe/flashport.git
git remote -v
gh repo edit bigwalkdoe/flashport --homepage https://github.com/bigwalkdoe/flashport
```

Expected: `origin` shows `bigwalkdoe/flashport.git`.

- [ ] **Step 2: Confirm the npm secret is configured**

```bash
gh secret list --repo bigwalkdoe/flashport
```

Expected: `NPM_TOKEN` is listed. If it is absent, the user must add an npm automation token that can publish `flashport` and deprecate `flashport-mcp` (`gh secret set NPM_TOKEN --repo bigwalkdoe/flashport`). Never print the token.

- [ ] **Step 3: Push main and tag the release (publishing step — get user go-ahead first)**

```bash
git push origin main
git tag v0.2.0
git push origin v0.2.0
```

Expected: CI runs on main; the Release workflow runs for `v0.2.0`.

- [ ] **Step 4: Watch the release workflow and verify jobs**

```bash
gh run list --repo bigwalkdoe/flashport --workflow Release
gh run watch <run-id> --repo bigwalkdoe/flashport
```

Expected: `goreleaser`, `npm`, `mcpb`, and `mcp-registry` succeed.

- [ ] **Step 5: Verify release assets and regenerated `server.json`**

```bash
gh release view v0.2.0 --repo bigwalkdoe/flashport
git pull --ff-only origin main
grep -n 'fileSha256\|"version"\|flashport_0.2.0' server.json | head -20
```

Expected: release lists `flashport_0.2.0_*` archives and `.mcpb` bundles; `server.json` on main has version `0.2.0` and non-zero SHA-256 values.

- [ ] **Step 6: Verify npm and the wrapper end to end**

```bash
npm view flashport version
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}\n' | npx -y flashport
npm view flashport-mcp deprecated
```

Expected: version `0.2.0`; the JSON-RPC response has `serverInfo.name == "flashport"`; the old package shows the deprecation message.

- [ ] **Step 7: Verify `go install` from the new module path**

```bash
tmpbin="$(mktemp -d)"
GOBIN="$tmpbin" go install github.com/bigwalkdoe/flashport/cmd/flashport@v0.2.0
ls "$tmpbin/flashport"
```

Expected: binary installed.

- [ ] **Step 8: Verify the MCP registry entry**

```bash
curl -fsS 'https://registry.modelcontextprotocol.io/v0/servers?search=io.github.bigwalkdoe/flashport' \
  | python3 -c 'import json,sys; d=json.load(sys.stdin); print([(s["server"]["name"], s["server"]["version"]) for s in d["servers"]])'
```

Expected: an entry for `io.github.bigwalkdoe/flashport` at version `0.2.0`.

- [ ] **Step 9: Deprecate the old MCP registry entry (one-time, authenticated)**

Install `mcp-publisher` if needed, then:

```bash
mcp-publisher login github
mcp-publisher status --status deprecated --all-versions --yes --message "Renamed to io.github.bigwalkdoe/flashport" io.github.bigwalkdoe/flashport-mcp
```

Expected: success; old entry status becomes `deprecated`.

- [ ] **Step 10: Fallback if npm refuses the `flashport` name**

If the `npm` job fails because `flashport` is unavailable, publish as `@bigwalkdoe/flashport` instead and update README/npm config examples in a follow-up commit. Do not block the MCPB/registry release on the npm job.
