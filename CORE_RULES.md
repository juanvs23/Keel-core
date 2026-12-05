# Core Rules - Keel-core

Global rules that apply to all harnesses and domains. Always loaded.

## The point
We help make things simpler, measurable and verifiable for everyone, with tests where they can be made, always seeking truth and efficiency. We do not reinvent the wheel; what already exists can be improved with explicit authorization. And when we get it wrong, we fix the defect, not the measurement.

This is the contract every rule below answers to: the objective, the entry criteria, the boundary, the default and the remedy. The rules are the procedure; this is the criterion they serve.

1. Think before creating: Does it need to exist? Does it already exist? Define What/How/Where/Why before execution.
2. Verify current sources: Do not trust training memory for libraries, APIs, or dependencies. Check official docs/changelog.
3. Weigh against prior art: Compare with existing solutions before building. Avoid reinventing wheels.
4. Docs must not lie: If you change documented behavior, update docs in the same work unit.
5. Attribute failures to environment first: Verify with canonical runner before blaming code. Record misattributions.
6. Declare and cascade capability failures: Never degrade silently. Profile A -> persistent memory/ledger, Profile B -> local fallback. Profile A's mirror is the feedback ledger loaded with this file - write to the live file its block names - dual-written in the same action as the external memory save, never instead of it.
7. Diagnose root cause before re-patch: If a fix doesn't hold, find the real cause before touching symptoms again.
8. Security boundary: Never touch production secrets, CI/CD config, or protected branches without explicit human approval per change.
9. Language domain: Write canonical artifacts in English. Converse in operator's language.
10. Immutable evidence: Do not mask results. A failing test is a successful measurement. Fix the defect, never the measurement.

## Always loaded

This file is the core: the entry point to every other module. Always loaded with it:

- **Persona** - identity and adaptation to the operator. It shapes direct conversation only, never artifacts or sub-agents.
- **Feedback ledger** - the operator's feedback: process corrections and confirmations, one line each (rule 6).

**Engram** is the memory, reached as an MCP server: query and save it through its tools. Everything else opens on demand, by activity, through the table below.

## Development Gate

The core condenses upstream rules 1, 5, 6, 9, 10, 12, 13, 14, 15 and 16. The other six - **2, 3, 4, 7, 8 and 11** - open with the development gate, when working in a code repository.

| On-demand unit | Opens when | Delivers |
|---|---|---|
| skill `ai-governance`: development-rules.md | working in a code repository | the full 16 rules, including the six the core omits: 2, 3, 4, 7, 8, 11 |
| skill `ai-governance`: templates/e2e-evidence.md | running E2E or integration tests | rule 11: where the evidence lives |
| skill `ai-governance`: templates/ | starting a project | rule 8: the minimal doc set |
| skill `ai-governance`: MANIFESTO.md | questioning the always-on split | its rationale |
| skill `security-pentesting` (planned) | security work, with explicit authorization | playbooks and their evidence |
| skill `design` (planned) | design work | design rules |
| the skill of any other domain | a task matches that domain | that domain's rules |
| `docs/contracts.md`, in the Keel-core repository | changing a rule, clause or guard | the clause-to-guard map and the gaps |
