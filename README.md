# Keel-core

Modular core of skills and tools for multi-harness: Claude Code, OpenCode, Codex, Pi.

**Ecosystem**
- `Keel-core` → stable core, Apache 2.0 license
- `xms-keel` → stable downstream, receives only stable releases from core
- `coltman-keel` → modern downstream, receives latest features from core, Apache 2.0 license

## Domains

1. **AI Governance** - policies, traceability, remote authorization, cross-project decisions
2. **Best Practices and Development** - dev-governance rules, condensed ODD, work units
3. **Security and Pentesting** - OWASP playbooks, auth, API, infrastructure with explicit authorization
4. **Advanced Development Agents** - model-tiered executors, risk reviewers, loops

## Token Budget Principle

Level 1 global core <3k tokens, always active.
Level 2 per-project core <4k tokens.
Level 3 agents by description only.
Level 4 skills on demand.

## Structure

- `skills/` - on-demand skills by domain
- `agents/` - agent definitions per harness
- `tools/` - helpers and scripts
- `docs/` - context, roadmap, changelog

## Quick start

```bash
git clone <repo>
npm run setup
```

## License

Apache 2.0 - Keel-core and coltman-keel
xms-keel: internal XPERIENCE license
