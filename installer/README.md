# Keel-core Installer

## Usage

```bash
./install.sh
# or
bash installer/install.sh
```

## What it does today

`installer/install.sh` is a **dependency check**, nothing more:

- Checks whether the `engram` binary is on `PATH` and prints its version, or prints install guidance if it is missing.
- Checks whether the `codegraph` binary is on `PATH` and prints its version, or prints install guidance if it is missing.
- Prints a note that Context7 is configured as an MCP server in the harness config.
- Reminds you to configure the MCP servers in your harness config.

## What it does not do

It **installs nothing**. Specifically, it does not:

- install packages or binaries via any package manager
- write harness configuration (no `~/.claude/`, `~/.codex/`, `~/.config/opencode/opencode.json` or `~/.pi/` blocks)
- create symlinks to the core, the persona or the feedback ledger
- install or register skills
- wire or start MCP servers

Installing the always-on core into a harness is planned work (roadmap Phase 2); the contract for what the installer must eventually do is step `P2.2`.
