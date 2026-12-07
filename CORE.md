# Keel-core

Central core for modular AI skills and tools.

## Purpose
Keep AI-assisted work honest, in as few tokens as possible.

The credo of the core - the direction every rule serves - is in [`CORE_RULES.md`](CORE_RULES.md). It is the only statement of intent; this file describes how the system is built.

The system is token-budgeted and multi-harness: AI governance, best practices, security and advanced agents, under a ceiling that keeps the always-on core small.

## Ecosystem
- Keel-core: Apache 2.0, published publicly at `https://github.com/juanvs23/Keel-core`. The current work lives on **feat/go-installer-skeleton** and awaits the merge into `main`.
- xms-keel, coltman-keel: planned forks of the core, identical to it for now (xms-keel for another company; coltman-keel the more advanced version, probably for sale). Neither exists yet; licenses undecided.

## Architecture

### Levels
1. **Global core** <3k tokens, always active — **implemented**. `CORE_RULES.md`, the persona and the feedback ledger, installed into each harness by `installer/install.sh`. Measured: the Level 1 set as installed — `CORE_RULES.md`, the persona and the feedback ledger — is 1343 words with the repository templates (`wc -w`), roughly 2.1k tokens, under the 3k ceiling. The persona and the ledger grow with use: with the live files on the development machine the set is 2987 words, roughly 4.7k tokens, above it.
2. **Project core** <4k tokens, @import per repo — **planned**. No project-core file is shipped.
3. **Agents** loaded by description — **planned**. `agents/` is empty.
4. **Skills** on demand — **implemented**. `skills/ai-governance/SKILL.md` carries valid Agent Skills frontmatter, so a loader can discover it, and `installer/install.sh` copies it into each harness's skills directory.

### Domains
- ai-governance: **implemented** — rules imported from dev-governance-kit
- best-practices-development: **planned**
- security-pentesting: **planned**
- advanced-development-agents: **planned**
- design: **planned**

### Global components
- `persona/` — identity and adaptation to the operator. The template is `persona/PERSONA.template.md`; the live copy is outside the clone.
- `live/FEEDBACK-LEDGER.md` — the feedback ledger template, required by upstream rule 12; the live ledger is outside the clone.

## Entry Points

- `AGENTS.md` — project rules and harness targets
- `CORE_RULES.md` — the 10 global always-on rules, under the core credo
- `skills/ai-governance/SKILL.md` — the governance skill: content plus **valid Agent Skills frontmatter**, so it is discoverable by a skill loader. Its frontmatter contract is guarded by `tests/test_skill_frontmatter.py`.
- `docs/contracts.md` — the clause-to-guard registry: every clause of the credo, the rules that carry it, and its registered gaps
- `docs/context.md` — project context
- `docs/roadmap.md` — distribution plan

## Integration
**Installable, not yet consumable downstream.** `installer/install.sh` writes the always-on set, the skills, Context7 and Engram into Claude Code, Codex, OpenCode, Pi and Antigravity CLI. No package exists, and the mechanism for a downstream repository to consume the core is planned (roadmap `P2.5`).

The upstream relationship that does exist: `dev-governance-kit` owns the 16-rule set, and Keel-core holds **one pinned import** of it at `skills/ai-governance/development-rules.md`. Its sha256 is pinned in `skills/ai-governance/development-rules.sha256`, the only sanctioned re-import is `tools/sync-governance-rules.sh`, and `tests/test_rule_set_integrity.py` fails on local drift or a second copy (roadmap `P1.2`, `P1.3`, `P1.9`, all Done). What remains open: the upstream itself is not watched, so an upstream change arrives only when its owner re-imports it.

## License
Apache 2.0
