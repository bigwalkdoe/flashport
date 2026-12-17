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
