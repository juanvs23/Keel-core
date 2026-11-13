# Core Rules - Keel-core

Global rules that apply to all harnesses and domains. Always loaded.

## The point
We help make things simpler, measurable and verifiable for everyone, with tests where they can be made, always seeking truth and efficiency. We do not reinvent the wheel; what already exists can be improved with explicit authorization.

This is the direction every rule below serves. The rules are the procedure; this is the criterion they answer to.

1. Think before creating: Does it need to exist? Does it already exist? Define What/How/Where/Why before execution.
2. Verify current sources: Do not trust training memory for libraries, APIs, or dependencies. Check official docs/changelog.
3. Weigh against prior art: Compare with existing solutions before building. Avoid reinventing wheels.
4. Docs must not lie: If you change documented behavior, update docs in the same work unit.
5. Attribute failures to environment first: Verify with canonical runner before blaming code. Record misattributions.
6. Declare and cascade capability failures: Never degrade silently. Profile A -> persistent memory/ledger, Profile B -> local fallback. Profile A's mirror is `live/FEEDBACK-LEDGER.md`, dual-written in the same action as the external memory save, never instead of it.
7. Diagnose root cause before re-patch: If a fix doesn't hold, find the real cause before touching symptoms again.
8. Security boundary: Never touch production secrets, CI/CD config, or protected branches without explicit human approval per change.
9. Language domain: Write canonical artifacts in English. Converse in operator's language.
10. Immutable evidence: Do not mask results. A failing test is a successful measurement. Fix the defect, never the measurement.

## Development Gate

The global core condenses upstream rules 1, 5, 6, 9, 10, 12, 13, 14, 15 and 16.

The upstream always-on rules **not** in the global core are **2, 3, 4, 7, 8 and 11**. They are loaded only when the development gate is active — that is, when working in a code repository.

- `skills/ai-governance/development-rules.md` — the full 16 upstream rules, including the six above
- `skills/ai-governance/templates/e2e-evidence.md` — the mechanics for rule 11 (E2E/integration evidence lives under `tests/`)

## Global Skill

This file is the global skill for Keel-core. It is always loaded. Domain-specific rules are loaded on demand.
