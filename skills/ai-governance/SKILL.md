---
name: ai-governance
description: Governance rules for AI-assisted development - the sixteen development rules, YAGNI discipline, debt contracts, immutable test evidence, remote-operation authorization and the language domain contract. Use before any non-trivial code change, when a change alters documented behavior, when work is deferred or a shortcut is taken, when running E2E or integration tests, when touching secrets, CI/CD or protected branches, and when deciding whether a failed capability must be declared and cascaded.
license: Apache-2.0
metadata:
  status: implemented
  contract: skills/ai-governance/development-rules.md
  tools: "none - the skill loads rules, it runs no tools"
  upstream: dev-governance-kit
---

# AI Governance Skill

Source of truth: the upstream `dev-governance-kit`, which owns the 16-rule set.

This skill provides the governance rules and development practices that form the core of Keel-core AI governance domain.

## Core Assets

- `development-rules.md` - the 16 upstream development rules. Upstream loads them always-on; Keel-core condenses ten into `CORE_RULES.md` (always-on) and serves this full set on demand, a recorded deviation in `docs/context.md`
- `MANIFESTO.md` - design rationale

## Sources

- `https://agentskills.io/specification.md` - Source of the Agent Skills open standard behind this skill's frontmatter contract.
- `https://keepachangelog.com/en/1.1.0/` - Source of the format used by the changelog template.

## Usage

Load rules before any non-trivial code change. Rules govern how tasks are approached, not one-off procedures.

## Integration

Keel-core consumes the dev-governance-kit as upstream, which **owns** the 16-rule set. The rules live here as a single imported copy, `development-rules.md`, pinned by the sha256 of the copy that was imported (`development-rules.sha256`): a local edit becomes detectable, and a re-import shows up in the diff instead of happening silently.

The only sanctioned way to change the import is `tools/sync-governance-rules.sh <path-to-dev-governance-kit>`, which takes the upstream path as an argument so that this repository carries no machine path. `tests/test_rule_set_integrity.py` fails when the rule set drifts from its pin, when a second copy reappears, or when the import stops carrying the sixteen rules.

The credo of the core - the direction these rules serve - is the "The point" section of `CORE_RULES.md`.

## Frontmatter

The frontmatter follows the Agent Skills open standard (`https://agentskills.io/specification.md`), which Claude Code, OpenCode, Codex and Pi all implement: `name` and `description` are required, `name` must match the directory name, and `description` must state when the skill applies. The repository's own keys live under `metadata` because that is where the standard puts non-standard metadata - do not promote them to top-level fields.

## Domains Covered

- Think before writing, YAGNI, debt contracts
- Docs must not lie
- Test evidence immutability
- Remote operation authorization
- Language domain contract
