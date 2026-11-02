#!/usr/bin/env bash
set -euo pipefail

echo "Keel-core installer"
echo "Checking dependencies..."

# Engram
if command -v engram >/dev/null 2>&1; then
  echo "✓ Engram found: $(engram --version 2>&1)"
else
  echo "✗ Engram not found. Install from https://github.com/Gentleman-Programming/engram"
fi

# CodeGraph
if command -v codegraph >/dev/null 2>&1; then
  echo "✓ CodeGraph found: $(codegraph --version 2>&1)"
else
  echo "✗ CodeGraph not found. Install via npm: npm install -g @colbymchenry/codegraph"
fi

# Context7 MCP
echo "Context7 is configured via MCP server in Claude Code/OpenCode config."

echo "Installer complete. Configure MCP servers in your harness config."
