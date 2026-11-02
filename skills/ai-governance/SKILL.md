# AI Governance Skill

Source of truth: `/mnt/1TB/proyects/xms/dev-governance-kit`

This skill provides the governance rules and development practices that form the core of Keel-core AI governance domain.

## Core Assets

- `development-rules.md` - 16 always-on development rules
- `MANIFESTO.md` - design rationale

## Usage

Load rules before any non-trivial code change. Rules govern how tasks are approached, not one-off procedures.

## Integration

Keel-core consumes the dev-governance-kit as upstream. Changes to governance rules are made in dev-governance-kit and propagated to Keel-core via sync.

## Domains Covered

- Think before writing, YAGNI, debt contracts
- Docs must not lie
- Test evidence immutability
- Remote operation authorization
- Language domain contract
