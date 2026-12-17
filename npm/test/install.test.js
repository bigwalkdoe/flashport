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
