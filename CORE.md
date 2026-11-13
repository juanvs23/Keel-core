# Keel-core

Central core for modular AI skills and tools.

## Purpose
Provide a token-budgeted, multi-harness system for AI governance, best practices, security, and advanced agents.

## Ecosystem
- Keel-core: Apache 2.0. In development, unpublished — no git remote.
- xms-keel, coltman-keel: planned downstreams. Neither exists yet; licenses undecided.

## Architecture

### Levels
1. **Global core** <3k tokens, always active — **implemented**. The always-on set is `AGENTS.md` + `CORE.md` + `CORE_RULES.md`, measured at 859 words (~1.5k tokens), well under the ceiling.
2. **Project core** <4k tokens, @import per repo — **planned**. No project-core file is shipped.
3. **Agents** loaded by description — **planned**. `agents/` is empty.
4. **Skills** on demand — **partial**. `skills/ai-governance/` exists as content, but `skills/ai-governance/SKILL.md` has no frontmatter, so no loader can discover it yet.

### Domains
- ai-governance: **implemented** — rules imported from dev-governance-kit
- best-practices-development: **planned**
- security-pentesting: **planned**
- advanced-development-agents: **planned**

### Global components
- `persona/` — the operator's voice template. Present (`persona/PERSONA.template.md`).
- `live/FEEDBACK-LEDGER.md` — the Profile A memory mirror required by upstream rule 12. Present.

## Entry Points

- `AGENTS.md` — project rules and harness targets
- `CORE_RULES.md` — the 10 global always-on rules
- `skills/ai-governance/SKILL.md` — the governance skill **content**, but it carries **no YAML frontmatter**, so it is **not discoverable by a skill loader**. Adding the frontmatter is roadmap step `P1.1`, not a claim of readiness.
- `docs/context.md` — project context
- `docs/roadmap.md` — distribution plan

## Integration
**Not consumable today.** No git remote is configured, no npm package exists, and no installer writes into a harness. Downstream consumption is planned (roadmap Phase 2).

The upstream relationship that does exist: `dev-governance-kit` owns the 16-rule set, and Keel-core holds a **manual copy** of it — two byte-identical files in this repository plus a third upstream, with **no synchronization mechanism**, so drift would be silent. That is a recorded deviation, not a designed mechanism; resolution is roadmap step `P1.3`.

## License
Apache 2.0
