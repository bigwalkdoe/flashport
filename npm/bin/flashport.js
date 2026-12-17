#!/usr/bin/env node
const fs = require("node:fs");
const path = require("node:path");
const { spawn } = require("node:child_process");

function candidates() {
  const bins = [];
  if (process.env.FLASHPORT_BIN) bins.push(process.env.FLASHPORT_BIN);
  const vendored = path.join(
    __dirname,
    "..",
    "vendor",
    process.platform === "win32" ? "flashport.exe" : "flashport"
  );
  if (fs.existsSync(vendored) && !bins.includes(vendored)) bins.push(vendored);
  if (!bins.includes("flashport")) bins.push("flashport");
  return bins;
}

function tryNext(bins, index, args) {
  if (index >= bins.length) {
    console.error(
      "flashport: binary not found. Install it with `go install github.com/bigwalkdoe/flashport/cmd/flashport@latest`, download a release from https://github.com/bigwalkdoe/flashport/releases, or set FLASHPORT_BIN."
    );
    process.exit(1);
  }
  const bin = bins[index];
  const child = spawn(bin, args, { stdio: "inherit" });
  const forward = (signal) => {
    if (child.exitCode === null && child.signalCode === null) child.kill(signal);
  };
  const onSigInt = () => forward("SIGINT");
  const onSigTerm = () => forward("SIGTERM");
  child.on("spawn", () => {
    process.on("SIGINT", onSigInt);
    process.on("SIGTERM", onSigTerm);
  });
  child.on("error", (err) => {
    process.removeListener("SIGINT", onSigInt);
    process.removeListener("SIGTERM", onSigTerm);
    if (err.code === "ENOENT") {
      tryNext(bins, index + 1, args);
      return;
    }
    console.error(`flashport: failed to start ${bin}: ${err.message}`);
    process.exit(1);
  });
  child.on("exit", (code, signal) => {
    process.removeListener("SIGINT", onSigInt);
    process.removeListener("SIGTERM", onSigTerm);
    if (signal) {
      process.kill(process.pid, signal);
      return;
    }
    process.exit(code ?? 1);
  });
}

tryNext(candidates(), 0, process.argv.slice(2));
