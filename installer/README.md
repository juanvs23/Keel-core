# Keel-core Installer

One command installs the development rules, Context7 and Engram into every harness it finds.

```bash
bash installer/install.sh --dry-run   # see the plan, change nothing
bash installer/install.sh             # install
bash installer/install.sh --uninstall # remove only what it added
```

`--only claude,pi` limits the run to the harnesses named. Requires `bash` and `python3`; `node`, `npm` and `git` for the rules; `curl` only when Engram has to be downloaded.

## Targets

| Harness | Rules file | MCP config | Registered with |
|---|---|---|---|
| Claude Code CLI and Claude Code desktop | `~/.claude/CLAUDE.md` (inside `CLAUDE_CONFIG_DIR` when set) | `~/.claude.json` (inside `CLAUDE_CONFIG_DIR` when set) | `claude mcp add --scope user` |
| Codex | `~/.codex/AGENTS.md` (or inside `CODEX_HOME`) | `~/.codex/config.toml` | `codex mcp add` |
| OpenCode | `~/.config/opencode/AGENTS.md` | `~/.config/opencode/opencode.json` | `opencode mcp add --global` |
| Pi | `~/.pi/agent/AGENTS.md` (or inside `PI_CODING_AGENT_DIR`) | `~/.pi/agent/mcp.json` | `pi mcp add` |
| Antigravity CLI | `~/.gemini/config/AGENTS.md` | `~/.gemini/config/mcp_config.json` | direct JSON edit: `agy` has no documented `mcp add` command |

Claude Code desktop reads the same configuration files as the CLI, so one target serves both. A harness is detected when its CLI is on `PATH` or its configuration directory exists. Registering an MCP server needs the harness's CLI, except for Antigravity.

Each harness's own CLI writes its own config, so a format change in a harness (OpenCode 2 moved servers into a `servers` object inside `mcp`) is the harness's concern, not this script's.

## What it installs

- **Development rules** — delivered by the installer of `dev-governance-kit`, the upstream owner of the rules and of their managed blocks; Keel-core does not reimplement it. Keel-core feeds it the pinned `skills/ai-governance/development-rules.md` through a delivery config generated for the detected harnesses, with their real paths. Claude Code gets one `@import` line pointing at the pinned file in this clone; the other harnesses, Antigravity included as one more config entry, get the rules inline in a `governance-kit:development-rules` block.
  - The kit is cloned from `https://github.com/jcarlos-coder/xms-gobernanza-ai` into `~/.local/share/keel-core/dev-governance-kit`, checked out at the commit pinned in `installer/install.sh`, and its dependencies installed with `npm ci`. A new kit version is a visible change of that pin.
  - `KEEL_KIT_DIR` points at an existing kit clone instead, used as it is.
- **Context7** — the remote server `https://mcp.context7.com/mcp`. When `CONTEXT7_API_KEY` is set it is sent as a bearer token: as a header for Claude Code, OpenCode and Antigravity, and as an environment-variable reference for Pi. For Codex the key is not passed; the run prints the one line to add by hand.
- **Engram** — the local server `engram mcp --tools=agent`. When the `engram` binary is missing it is installed with Homebrew if present; otherwise the latest release for the platform is downloaded from GitHub, its sha256 is checked against the checksum file published with the release, and it is placed in `~/.local/bin`. A checksum mismatch installs nothing.

## What it respects

- An MCP server named `context7` or `engram` that already exists is left as it is and reported `present`.
- A Claude Code rules file that already imports another file named development-rules.md is left as it is and reported `respected`, so the rules are never loaded twice.
- A `governance-kit:development-rules` block belongs to the kit. When its content matches the pinned rules it is reported `present`; when it differs, the kit refreshes it to the pinned rules and the run reports `updated`. Keel-core never claims a block it did not create.
- An OpenCode entry in the legacy V1 shape (the server directly under `mcp`) is not counted as installed, because OpenCode 2 reads only the `servers` object inside `mcp`. The legacy entry is left untouched and a V2 entry is added beside it.

## Safety

- `--dry-run` writes no file in the harnesses and calls no harness CLI; it runs the kit only with `--status`, which reads.
- Every file is copied to `<file>.keel-bak-<timestamp>` before its first change in a run.
- What the installer adds is recorded in `~/.local/state/keel-core/installed`; `--uninstall` removes only that. A server or a rules block it found already there is never removed, even when the run refreshed it. The kit has no uninstall of its own, so Keel-core removes the blocks it recorded.
- Running it twice changes nothing.
- A failed step is reported and the run continues with the other harnesses; the exit code is non-zero when any step failed.

## What it does not do

- Install the always-on core files (`CORE.md`, `CORE_RULES.md`), skills, agents or the persona (roadmap `P2.7`).
- Configure any MCP server other than Context7 and Engram.
- Overwrite a server it did not create.
- Edit `~/.codex/AGENTS.override.md` or any project-level file.
- Remove an MCP server from `~/.config/opencode/opencode.jsonc`, or from Codex and Claude Code when their CLI is not on `PATH`: the run names the file to edit by hand.

## Verification

`tests/test_installer.py` runs the script in a temporary home directory with stub harness CLIs that write the files the real CLIs write, and a stub `node` that reproduces the kit's observable behaviour from its sources. It checks installation into all five targets, idempotence, respect of existing configuration, the refresh of a drifted block, the legacy OpenCode case, `CLAUDE_CONFIG_DIR`, dry run, backups, `--only` and uninstall. It never touches the network or the operator's configuration.

One test runs the real kit instead of the stub when `KEEL_TEST_KIT_DIR` names a kit clone with its dependencies installed; it is skipped otherwise, so the CI does not run it. It passed against the pinned commit on the development machine.

The stubs cannot prove that the real CLIs keep accepting these flags. The flags were checked against `claude` (Claude Code), `opencode` v2.4.4 and `pi` 1.6.0 `--help`; the Codex and Antigravity commands come from their official documentation, and neither CLI was available to run.

## Known limit

The pinned kit commit lives on the kit's branch `feat/multi-harness-delivery`, which is not yet published on its remote. Until it is, the rules step fails with `commit … is not published`, unless `KEEL_KIT_DIR` points at a local clone; Context7 and Engram install regardless.
