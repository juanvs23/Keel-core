# Roadmap

## Distribution
- Keel-core → stable, Apache 2.0
- xms-keel → stable downstream, releases only
- coltman-keel → modern downstream, Apache 2.0, recent features

## Status Overview
**Completed**: Project renamed to Keel-core, Apache 2.0 license, docs in English, skill folders renamed to English, AI Governance imported from dev-governance-kit, persona moved to core root, CORE.md and CORE_RULES.md created, feedback-ledger in live/, installer scaffold created, Engram memory saved via CLI.
**Active**: Installer wiring for Engram/CodeGraph/Context7 dual-write, core skill wiring.
**Blocked**: Engram MCP mem_save registration.

## Phase 0 - Core Foundation
- [x] Global core 700-900 tokens via CORE_RULES.md
- [x] Project core rules generalized from dev-governance-kit
- [x] Development gate in CORE_RULES.md
- [x] Persona system moved to core root persona/PERSONA.template.md
- [x] Feedback-ledger live/FEEDBACK-LEDGER.md for Profile A
- [x] CORE.md as main entry
- [ ] Measure tokens with /cost before/after
- [ ] Dual-write rule explicitly referenced in CORE_RULES.md

## Phase 1 - Claude Code
- [x] AGENTS.md in English with harness targets
- [ ] Skills: risk-review, odd-track
- [ ] Agents: executor-light, executor, explorer, reviewer-risk
- [x] Installer scaffold installer/install.sh
- [ ] npx installer to write blocks in ~/.claude
- [ ] Symlinks for persona, CORE_RULES, feedback-ledger

## Phase 2 - Codex
- [ ] Adapt AGENTS.md format
- [ ] Verify on-demand skills
- [ ] Sync dev-governance-kit → Keel-core ai-governance domain

## Phase 3 - OpenCode
- [ ] Own default agent
- [ ] Migrate sdd-* if applicable

## Phase 4 - Pi
- [ ] Direct Engram integration without gentle-engram
- [ ] Pi agents

## Next Immediate Actions
1. Finalize installer to wire MCP servers and symlinks for Engram/CodeGraph/Context7
2. Add explicit dual-write rule in CORE_RULES referencing feedback-ledger
3. Create sync script for dev-governance-kit → Keel-core ai-governance domain
4. Update CORE.md to declare persona/ as global component
5. Measure token budget with /cost before/after core load

## Skills by Domain
### AI Governance
- policy-check
- decision-ledger
- remote-auth

### Best Practices
- dev-rules-core
- odd-minimal
- work-unit-commits

### Security
- sec-review-playbook
- pentest-web
- pentest-auth
- pentest-api

### Advanced Agents
- loop-runner
- verifier
