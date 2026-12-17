const crypto = require("node:crypto");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { execFileSync } = require("node:child_process");

const REPO = "bigwalkdoe/flashport";
const RELEASE_BASE = `https://github.com/${REPO}/releases/download`;

const PLATFORMS = { linux: "linux", darwin: "darwin", win32: "windows" };
const ARCHES = { x64: "amd64", arm64: "arm64" };

function target(platform, arch) {
  const osName = PLATFORMS[platform];
  if (!osName) throw new Error(`unsupported platform: ${platform}`);
  const goarch = ARCHES[arch];
  if (!goarch) throw new Error(`unsupported arch: ${arch}`);
  return {
    os: osName,
    goarch,
    ext: osName === "windows" ? "zip" : "tar.gz",
    binary: osName === "windows" ? "flashport.exe" : "flashport",
  };
}

function archiveName(version, platform, arch) {
  const t = target(platform, arch);
  return `flashport_${version}_${t.os}_${t.goarch}.${t.ext}`;
}

function sha256Hex(buf) {
  return crypto.createHash("sha256").update(buf).digest("hex");
}

function verifyChecksum(buf, expectedHex) {
  return sha256Hex(buf) === String(expectedHex).toLowerCase();
}

function parseChecksums(text) {
  const map = new Map();
  for (const line of text.split(/\r?\n/)) {
    const m = /^([0-9a-f]{64})\s+\*?(.+?)\s*$/i.exec(line);
    if (m) map.set(m[2], m[1].toLowerCase());
  }
  return map;
}

function findBinary(root, platform) {
  const name = platform === "win32" ? "flashport.exe" : "flashport";
  function walk(dir) {
    let entries;
    try {
      entries = fs.readdirSync(dir, { withFileTypes: true });
    } catch {
      return null;
    }
    for (const entry of entries) {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) {
        const found = walk(full);
        if (found) return found;
      } else if (entry.isFile() && entry.name === name) {
        return full;
      }
    }
    return null;
  }
  return walk(root);
}

async function fetchOrThrow(url) {
  const res = await fetch(url);
  if (!res.ok) throw new Error(`download failed (${res.status}): ${url}`);
  return Buffer.from(await res.arrayBuffer());
}

async function install() {
  if (process.env.FLASHPORT_BIN || process.env.FLASHPORT_SKIP_DOWNLOAD === "1") {
    return { skipped: true };
  }
  const { version } = require("../package.json");
  const t = target(process.platform, process.arch);
  const vendor = path.join(__dirname, "..", "vendor");
  const vendorBin = path.join(vendor, t.binary);
  const marker = path.join(vendor, ".version");
  if (fs.existsSync(vendorBin) && fs.existsSync(marker) && fs.readFileSync(marker, "utf8").trim() === version) {
    return { skipped: true };
  }
  const file = archiveName(version, process.platform, process.arch);
  const base = `${RELEASE_BASE}/v${version}`;
  const [archive, checksums] = await Promise.all([
    fetchOrThrow(`${base}/${file}`),
    fetchOrThrow(`${base}/checksums.txt`),
  ]);
  const expected = parseChecksums(checksums.toString("utf8")).get(file);
  if (!expected) throw new Error(`no checksum found for ${file}`);
  if (!verifyChecksum(archive, expected)) throw new Error(`checksum mismatch for ${file}`);
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), "flashport-"));
  try {
    const archivePath = path.join(tmp, file);
    fs.writeFileSync(archivePath, archive);
    const extractDir = path.join(tmp, "extract");
    fs.mkdirSync(extractDir);
    execFileSync("tar", [t.ext === "zip" ? "-xf" : "-xzf", archivePath, "-C", extractDir], { stdio: "pipe" });
    const found = findBinary(extractDir, process.platform);
    if (!found) throw new Error(`no ${t.binary} found in ${file}`);
    fs.mkdirSync(vendor, { recursive: true });
    fs.copyFileSync(found, vendorBin);
    fs.chmodSync(vendorBin, 0o755);
    fs.writeFileSync(marker, version + "\n");
    return { installed: true, path: vendorBin };
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
}

module.exports = {
  target,
  archiveName,
  sha256Hex,
  verifyChecksum,
  parseChecksums,
  findBinary,
  install,
};

if (require.main === module) {
  install().catch((err) => {
    console.warn("[flashport] could not download the binary: " + err.message);
    console.warn(
      "[flashport] Install it with `go install github.com/bigwalkdoe/flashport/cmd/flashport@latest`, download a release from https://github.com/bigwalkdoe/flashport/releases, or set FLASHPORT_BIN."
    );
  });
}
