# Keel-core

Central core for modular AI skills and tools.

## Purpose
Provide a token-budgeted, multi-harness system for AI governance, best practices, security, and advanced agents.

## Ecosystem
- Keel-core: Apache 2.0 stable core
- xms-keel: stable downstream, internal XPERIENCE
- coltman-keel: modern downstream, Apache 2.0

## Architecture

### Levels
1. **Global core** <3k tokens, always active
2. **Project core** <4k tokens, @import per repo
3. **Agents** loaded by description
4. **Skills** on demand

### Domains
- ai-governance: rules from dev-governance-kit
- best-practices-development: dev rules, ODD minimal, work units
- security-pentesting: authorized playbooks
- advanced-development-agents: model tiering, loops

## Entry Points

- `AGENTS.md` - project rules and harness targets
- `skills/ai-governance/SKILL.md` - governance source of truth
- `docs/context.md` - project context
- `docs/roadmap.md` - distribution plan

## Integration
Keel-core is consumed by downstream repos via git submodule or npx installer. Changes to governance rules propagate from dev-governance-kit → Keel-core → downstream.

## License
Apache 2.0
