---
name: ai-governance
description: Governance rules for AI-assisted development - the always-on development rules, YAGNI discipline, debt contracts, immutable test evidence, remote-operation authorization and the language domain contract. Use before any non-trivial code change, when a change alters documented behavior, when work is deferred or a shortcut is taken, when running E2E or integration tests, when touching secrets, CI/CD or protected branches, and when deciding whether a failed capability must be declared and cascaded.
license: Apache-2.0
metadata:
  status: implemented
  contract: skills/ai-governance/development-rules.md
  tools: "none - the skill loads rules, it runs no tools"
  upstream: dev-governance-kit
---

# AI Governance Skill

Source of truth: `/mnt/1TB/proyects/xms/dev-governance-kit`

This skill provides the governance rules and development practices that form the core of Keel-core AI governance domain.

## Core Assets

- `development-rules.md` - 16 always-on development rules
- `MANIFESTO.md` - design rationale

## Usage

Load rules before any non-trivial code change. Rules govern how tasks are approached, not one-off procedures.

## Integration

Keel-core consumes the dev-governance-kit as upstream. The rules are **copied manually**: there is no sync script, so drift between the upstream copy and this one is currently undetected. The ownership decision and the drift check are roadmap steps `P1.2` and `P1.3`.

The credo of the core - the direction these rules serve - is the "The point" section of `CORE_RULES.md`.

## Frontmatter

The frontmatter follows the Agent Skills open standard (`https://agentskills.io/specification.md`), which Claude Code, OpenCode, Codex and Pi all implement: `name` and `description` are required, `name` must match the directory name, and `description` must state when the skill applies. The repository's own keys live under `metadata` because that is where the standard puts non-standard metadata - do not promote them to top-level fields.

## Domains Covered

- Think before writing, YAGNI, debt contracts
- Docs must not lie
- Test evidence immutability
- Remote operation authorization
- Language domain contract
