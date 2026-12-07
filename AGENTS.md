# AGENTS.md - Keel-core

## Stack
- Harness: Claude Code (CLI and desktop), OpenCode, Codex, Pi, Antigravity CLI
- Memory: Engram
- Docs: Context7, CodeGraph
- Artifact language: English
- Conversation language: Spanish

## Project Rules
1. Think before creating: does it need to exist? does it already exist?
2. Tokens first: minimal core, rest on demand
3. Security by default: explicit authorization for pentest and remote
4. Docs must not lie: update docs in same work unit
5. Immutable evidence: test fails = defect, do not mask results
6. Don't add a rule that repeats one already in the core, a module or this file. A rule is a duplicate when it states the same concept, whatever its wording; reinforcing an existing rule is not a reason to add it. Every proposed rule is analyzed before it lands, and the analysis is stated with the proposal:
   - Effect on the models: what it improves and what it worsens in how they carry out their tasks.
   - Conflict: whether it contradicts any existing rule in the core, a module or this file, under any concept, not only the one it targets.
7. The rules in this file apply only when working on this repository. The installer does not deliver them: they are not part of the core and never reach another project.

## Commands
- Tests: `bash tools/run-guards.sh` — from any directory; the script owns the command, so the documentation and the CI cannot drift from it

## Domains
Implemented:
- `skills/ai-governance/`

Planned (no content — git cannot track an empty directory, so a fresh clone does not have them; see `docs/roadmap.md` Phase 3):
- `skills/best-practices-development/` — planned
- `skills/security-pentesting/` — planned
- `skills/advanced-development-agents/` — planned
- `skills/design/` — planned

## Conventions
- Conventional commits
- Skills `gentle-ai-*` are repo-specific; unprefixed skills are portable
- Skills are loaded BEFORE writing code

## Delegation
Agent definitions are **planned**, not implemented: `agents/` is currently empty, so none of the roles below exists as a file yet.

- `executor-light` — mechanical tasks, cheapest model tier (Planned)
- `executor` — implementation (Planned)
- `explorer` — read-only investigation (Planned)
- `reviewer-risk` — read-only, activated by Risk: (Planned)

Until the definitions land (roadmap `P3.3`), delegation uses the harness's built-in agents.

## Harness targets
`bash installer/install.sh` writes the always-on set (core, persona, ledger), the skills, Context7 and Engram into each harness it detects; contract in `installer/README.md`.

- Claude Code (CLI and desktop): `$CLAUDE_CONFIG_DIR`, default `~/.claude/`
- Codex: `~/.codex/`
- OpenCode: `~/.config/opencode/`
- Pi: `~/.pi/agent/`
- Antigravity CLI: `~/.gemini/config/`
