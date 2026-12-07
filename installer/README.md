# Keel-core Installer

One command installs the Keel-core system into every harness it finds:

| Piece | Role | Loaded |
|---|---|---|
| `CORE_RULES.md` | the core: clear rules for any activity, and the entry point to every module | always |
| Persona | identity and adaptation to the operator | always |
| Feedback ledger | the operator's feedback | always |
| Skills | specialized rules: development today (`ai-governance`, with the full 16 rules), security and design planned | on demand, by activity |
| Engram | the memory | MCP server |
| Context7 | current documentation | MCP server |

```bash
bash installer/install.sh --dry-run   # see the plan, change nothing
bash installer/install.sh             # install
bash installer/install.sh --uninstall # remove only what it added
```

`--only claude,pi` limits the run to the harnesses named. Requires `bash` and `python3`; `node`, `npm` and `git` for the always-on set; `curl` only when Engram has to be downloaded.

## Targets

| Harness | Rules file | MCP config | Registered with |
|---|---|---|---|
| Claude Code CLI and Claude Code desktop | `~/.claude/CLAUDE.md` (inside `CLAUDE_CONFIG_DIR` when set) | `~/.claude.json` (inside `CLAUDE_CONFIG_DIR` when set) | `claude mcp add --scope user` |
| Codex | `~/.codex/AGENTS.md` (or inside `CODEX_HOME`) | `~/.codex/config.toml` | `codex mcp add` |
| OpenCode | `~/.config/opencode/AGENTS.md` | `~/.config/opencode/opencode.json` | `opencode mcp add --global` |
| Pi | `~/.pi/agent/AGENTS.md` (or inside `PI_CODING_AGENT_DIR`) | `~/.pi/agent/mcp.json` | `pi mcp add` |
| Antigravity CLI | `~/.gemini/config/AGENTS.md` | `~/.gemini/config/mcp_config.json` | direct JSON edit: `agy` has no documented `mcp add` command |

Claude Code desktop reads the same configuration files as the CLI, so one target serves both. A harness is detected when its CLI is on `PATH` or its configuration directory exists. Registering an MCP server needs the harness's CLI, except for Antigravity.

Skills are copied to `~/.claude/skills/` (inside `CLAUDE_CONFIG_DIR` when set) for Claude Code, to `~/.agents/skills/` once for Codex, OpenCode and Pi, which all read it, and to `~/.gemini/config/skills/` for Antigravity.

Each harness's own CLI writes its own config, so a format change in a harness (OpenCode 2 writes servers into a `servers` object inside `mcp`) is the harness's concern, not this script's.

## What it installs

- **Always-on set** — delivered by the installer of `dev-governance-kit`, the owner of the managed blocks; Keel-core does not reimplement it. Keel-core generates a delivery config for the detected harnesses, with their real paths:
  - `CORE_RULES.md` from an installed copy at `~/.local/state/keel-core/copies/core-rules.md`, never from this clone: an `@import` of that copy for Claude Code, a `governance-kit:keel-core-rules` block holding its content elsewhere. The copy is a snapshot of the clone, refreshed on every run: editing or moving the clone changes nothing a harness loads until the installer runs again.
  - The persona and the feedback ledger are **live files**: the agent writes to them, so each exists once, outside the clone, at `~/.config/keel-core/persona/PERSONA.md` and `~/.config/keel-core/live/FEEDBACK-LEDGER.md`. `KEEL_LIVE_DIR` moves both (pointing it at `~/.config/shared-agent-rules` reuses an existing setup with the same layout). A missing live file is created from the repository template; an existing one is never overwritten and never removed.
  - Claude Code imports a small pointer file that names the live file and imports it, so it always reads the current content. A harness without imports receives a block holding a copy of the live file that names it and says to write there; the copy is refreshed on every run. The pointer and copy files are kept in `~/.local/state/keel-core/copies`.
  - The kit is cloned from `https://github.com/jcarlos-coder/xms-gobernanza-ai` into `~/.local/share/keel-core/dev-governance-kit`, checked out at the commit pinned in `installer/install.sh`, and its dependencies installed with `npm ci`. A new kit version is a visible change of that pin. `KEEL_KIT_DIR` points at an existing kit clone instead, used as it is.
- **Skills** — every directory under `skills/` that holds a skill file (today: `skills/ai-governance/`, which carries the full development rules), copied whole into each skills directory, with an ownership file named .keel-core recording the content hash. Re-running refreshes a copy whose content differs from the clone. A copy is a snapshot: after a `git pull`, run the installer again.
- **Context7** — the remote server `https://mcp.context7.com/mcp`. When `CONTEXT7_API_KEY` is set it is sent as a bearer token: as a header for Claude Code, OpenCode and Antigravity, and as an environment-variable reference for Pi. For Codex the key is not passed; the run prints the one line to add by hand.
- **Engram** — the local server `engram mcp --tools=agent`. When the `engram` binary is missing it is installed with Homebrew if present; otherwise the latest release for the platform is downloaded from GitHub, its sha256 is checked against the checksum file published with the release, and it is placed in `~/.local/bin`. A checksum mismatch installs nothing.

## What it respects

- An MCP server named `context7` or `engram` that already exists is left as it is and reported `present`.
- A skill directory with the same name and without that ownership file was not installed by Keel-core: it is left as it is and reported `respected`, and uninstall never removes it.
- A `governance-kit` block belongs to the kit. When its content matches its source it is reported `present`; when it differs, the kit refreshes it and the run reports `updated`. Keel-core never claims a block it did not create.
- A rules file that already loads the full development rules always-on (a `governance-kit:development-rules` block or an import of a development-rules.md, from an earlier kit setup) is reported as a `note`: those rules now duplicate the on-demand skill. It is left for the operator to remove with the kit.
- An `@import` line that points at the clone's own `CORE_RULES.md` (the earlier delivery, or a hand-written one) is the operator's line: it is reported as a `note`, left alone and never removed. While it stays, the core loads twice and the clone is still read live; remove it by hand once the installed copy is in place.
- An OpenCode entry in the legacy V1 shape (the server directly under `mcp`) counts as installed and is reported `present`: OpenCode 2 still connects it (observed on v2.4.4), so a V2 entry beside it would register the server twice.

## Safety

- `--dry-run` writes no file in the harnesses and calls no harness CLI; it runs the kit only with `--status`, which reads.
- Every file is copied to `<file>.keel-bak-<timestamp>` before its first change in a run.
- What the installer adds is recorded in `~/.local/state/keel-core/installed`; `--uninstall` removes only that. A server or a rules block it found already there is never removed, even when the run refreshed it. The kit has no uninstall of its own, so Keel-core removes the blocks it recorded.
- Running it twice changes nothing.
- A failed step is reported and the run continues with the other harnesses; the exit code is non-zero when any step failed.

## What it does not do

- Install agents, or deliver `CORE.md`: it documents this repository and is not part of the always-on set.
- Configure any MCP server other than Context7 and Engram.
- Overwrite a server it did not create.
- Edit `~/.codex/AGENTS.override.md` or any project-level file.
- Remove an MCP server from `~/.config/opencode/opencode.jsonc`, or from Codex and Claude Code when their CLI is not on `PATH`: the run names the file to edit by hand.

## Verification

`tests/test_installer.py` runs the script in a temporary home directory with stub harness CLIs that write the files the real CLIs write, and a stub `node` that reproduces the kit's observable behaviour from its sources. It checks the always-on set and the skills in all five targets, that the full rules and `CORE.md` are not always-on, the live files (created from the templates, never overwritten, `KEEL_LIVE_DIR`, changes reaching the copies), the note on an earlier always-on rules block, idempotence, the respect and refresh of skill copies, respect of existing configuration, the refresh of a drifted block, the legacy OpenCode case, `CLAUDE_CONFIG_DIR`, dry run, backups, `--only` and uninstall. It never touches the network or the operator's configuration.

One test runs the real kit instead of the stub when `KEEL_TEST_KIT_DIR` names a kit clone with its dependencies installed; it is skipped otherwise, so the CI does not run it. It passed against the pinned commit on the development machine.

The stubs cannot prove that the real CLIs keep accepting these flags. The flags were checked against `claude` (Claude Code), `opencode` v2.4.4 and `pi` 1.6.0 `--help`; the Codex and Antigravity commands come from their official documentation, and neither CLI was available to run.

## Known limits

- The Level 1 ceiling (3k tokens) counts the live files. With the templates the always-on set is 1343 words, roughly 2.1k tokens; with the development machine's live persona and ledger it is 2987 words, roughly 4.7k tokens. The ledger grows with every entry, and how it stays within the budget is not decided.
- The pinned kit commit lives on the kit's branch `feat/multi-harness-delivery`, which is not yet published on its remote. Until it is, the always-on step fails with `commit … is not published`, unless `KEEL_KIT_DIR` points at a local clone; the skills, Context7 and Engram install regardless.
