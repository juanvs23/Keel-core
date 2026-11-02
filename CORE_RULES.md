# Core Rules - Keel-core

Global rules that apply to all harnesses and domains. Always loaded.

1. Think before creating: Does it need to exist? Does it already exist? Define What/How/Where/Why before execution.
2. Verify current sources: Do not trust training memory for libraries, APIs, or dependencies. Check official docs/changelog.
3. Weigh against prior art: Compare with existing solutions before building. Avoid reinventing wheels.
4. Docs must not lie: If you change documented behavior, update docs in the same work unit.
5. Attribute failures to environment first: Verify with canonical runner before blaming code. Record misattributions.
6. Declare and cascade capability failures: Never degrade silently. Profile A -> persistent memory/ledger, Profile B -> local fallback.
7. Diagnose root cause before re-patch: If a fix doesn't hold, find the real cause before touching symptoms again.
8. Security boundary: Never touch production secrets, CI/CD config, or protected branches without explicit human approval per change.
9. Language domain: Write canonical artifacts in English. Converse in operator's language.
10. Immutable evidence: Do not mask results. A failing test is a successful measurement. Fix the defect, never the measurement.

## Development Gate

If working in a code repository, load `skills/ai-governance/development-rules.md` and `skills/best-practices-development/*`.

Development mode adds rules 11-16 from AI Governance: debt contracts, YAGNI review, view/logic separation, E2E evidence location, etc.

## Global Skill

This file is the global skill for Keel-core. It is always loaded. Domain-specific rules are loaded on demand.
