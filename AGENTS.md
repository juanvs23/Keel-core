# AGENTS.md - Keel-core

## Stack
- Harness: Claude Code, OpenCode, Codex, Pi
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

## Commands
- Tests: `uv run python -m unittest discover -s tests -v` — from the repository root; `uv` resolves the interpreter and the locked dependencies

## Domains
Implemented:
- `skills/ai-governance/`

Planned (no content — git cannot track an empty directory, so a fresh clone does not have them; see `docs/roadmap.md` Phase 3):
- `skills/best-practices-development/` — planned
- `skills/security-pentesting/` — planned
- `skills/advanced-development-agents/` — planned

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
Target paths for the **planned installer** (roadmap Phase 2). Nothing is installed there today.

- Claude Code: `~/.claude/skills/`, `~/.claude/agents/`
- OpenCode: `~/.config/opencode/opencode.json` agents
- Codex: `~/.codex/skills/`
- Pi: `~/.pi/agent/agents/`
