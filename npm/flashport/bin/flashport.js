#!/usr/bin/env node
const { spawn } = require("child_process");
const path = require("path");

const bin = require.resolve("flashport-mcp/package.json");
const dir = path.dirname(bin);
const child = spawn(process.execPath, [path.join(dir, "bin", "flashport-mcp.js")].concat(process.argv.slice(2)), { stdio: "inherit" });
child.on("exit", (code) => process.exit(code ?? 0));
