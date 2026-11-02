# Project Context

## Purpose
Keel-core replaces the massive gentle-ai load of ~24k tokens with an on-demand modular system with clear token budget.

## Ecosystem
- Keel-core: Apache 2.0 stable modular core
- xms-keel: XPERIENCE stable downstream, receives only stable releases
- coltman-keel: modern downstream Apache 2.0, receives recent features

## Domain Structure
- **AI Governance**: cross-project decisions, feedback ledger, remote authorization, compliance
- **Best Practices and Development**: condensed dev-governance rules, minimal ODD, work unit commits
- **Security and Pentesting**: playbooks by type with explicit authorization and evidence in tests/
- **Advanced Agents**: model tiering, bounded loops, risk reviewers

## Vocabulary
- Global core: always active
- Project core: @import per repo
- On-demand skill: loaded on invocation
- Risk: risk line in feature doc

## Known Issues
- Pi depends on gentle-engram; migration pending direct Engram integration via MCP
- OpenCode default agent is gentle-orchestrator
- Skill-registry refresh per prompt generates latency

## Tools
Engram, Context7, CodeGraph, dev-governance-kit
