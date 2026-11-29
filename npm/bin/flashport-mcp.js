#!/usr/bin/env node
const { spawn } = require("child_process");
const path = require("path");
const fs = require("fs");

function findBinary() {
  if (process.env.FLASHPORT_MCP_BIN && fs.existsSync(process.env.FLASHPORT_MCP_BIN)) {
    return process.env.FLASHPORT_MCP_BIN;
  }
  const candidates = [
    path.join(__dirname, "..", "flashport-mcp"),
    path.join(__dirname, "flashport-mcp"),
    path.join(__dirname, "..", "..", "flashport-mcp"),
  ];
  for (const c of candidates) {
    if (fs.existsSync(c)) return c;
  }
  return "flashport-mcp";
}

const bin = findBinary();
const child = spawn(bin, [], { stdio: "inherit", env: process.env });
child.on("exit", (code, signal) => {
  if (signal) process.exit(1);
  process.exit(code ?? 0);
});
child.on("error", (err) => {
  console.error("flashport-mcp: failed to start binary:", err.message);
  console.error("");
  console.error("Tried to run:", bin);
  console.error("Fixes:");
  console.error("  - Install: go install github.com/bigwalkdoe/flashport-mcp/cmd/flashport-mcp@latest");
  console.error("  - Or set FLASHPORT_MCP_BIN to the full path of the flashport-mcp executable.");
  console.error("  - Or download a release from: https://github.com/bigwalkdoe/flashport-mcp/releases");
  process.exit(1);
});
