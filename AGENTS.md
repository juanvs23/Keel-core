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

## Domains
- ai-governance/
- best-practices-development/
- security-pentesting/
- advanced-development-agents/

## Conventions
- Conventional commits
- Skills `gentle-ai-*` are repo-specific; unprefixed skills are portable
- Skills are loaded BEFORE writing code

## Delegation
- Light executor: Haiku for mechanical tasks
- Executor: Sonnet for implementation
- Explorer: read-only
- Reviewer-risk: read-only, activated by Risk:

## Harness targets
Claude Code: `~/.claude/skills/`, `~/.claude/agents/`
OpenCode: `opencode.json` agents
Codex: `~/.codex/skills/`
Pi: `~/.pi/agent/agents/`
