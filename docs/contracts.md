# Contracts

The registry of the core's contracts.

A clause of the credo is a promise. The rules carry it. A guard verifies it. Where a clause has no verification, that gap is registered here with its owner and its slot — never hidden, never rounded off.

## How to read this

| Column | Meaning |
|---|---|
| Clause | One clause of the credo, quoted from `CORE_RULES.md` |
| Rules | The upstream rules that carry it, numbered as in `skills/ai-governance/development-rules.md` |
| Verification | The guard that proves it, or the registered gap |
| Slot | The roadmap step that closes the gap |

All sixteen upstream rules serve at least one clause, and no clause is carried by nothing.

## The clauses

| Clause | Rules | Verification | Status |
|---|---|---|---|
| "simpler, measurable and verifiable for everyone, with tests where they can be made" | 1, 2, 4, 5, 9, 11, 12, 15, 16 | `tests/test_skill_frontmatter.py` (skill contract), `tests/test_documented_paths.py` (the documentation against the tree), `tests/test_declared_domains.py` (the declared domains against the tree), `tests/test_named_skills.py` (the named skills against the tree), `tests/test_canonical_command.py` (the canonical command has one owner) | **Verified** — every Phase 1 slot closed: the core's own skills, documentation and inventory are checked |
| "always seeking truth and efficiency" | 1, 2, 3, 9, 10, 11, 12, 13, 16 | `tests/test_declared_domains.py` (a domain declared implemented holds content, and a domain holding content is declared), `tests/test_named_skills.py` (a skill named without a marker must exist), `.github/workflows/guards.yml` (the suite runs on every push, once the repository is published) | **Partial** — slot `P2.1` |
| "we do not reinvent the wheel" | 1, 5, 6, 8 | `tests/test_rule_set_integrity.py` (one copy of the rule set, pinned, with no second copy), `tests/test_declared_sources.py` (every external standard a skill cites is declared as a source of record) | **Verified** — the imported rule set has one pinned copy, and every external standard a skill cites is declared |
| "what already exists can be improved with explicit authorization" | 2, 3, 6, 7, 14 | none possible for the judgment; the enforceable part is the CI workflow, which exists and waits for the publication decision | **Gap registered** — slot `P2.1` |
| "when we get it wrong, we fix the defect, not the measurement" | 10, 13, 16 | none possible: the verification is the review | **Standing gap** — the operator's review is the check |

## Registered gaps

Two clauses are verified, one has partial verification, one has none, and one is a standing gap. Four gaps remain: two await the publication decision (`P2.1`), one awaits the owner's on-demand re-import and review, and one is a reviewer-discipline gap. The gaps below are grouped by cause, each with an owner rather than a surprise.

| Gap | Why it is open | Closes with |
|---|---|---|
| The CI workflow exists but runs nowhere | The repository has no remote, so GitHub Actions has nothing to execute; and what blocks a merge is branch protection, which lives on the remote | `P2.1` (publication target) |
| The upstream rule set is not watched | The import is pinned, so local drift is detected, but the upstream `dev-governance-kit` is re-imported by its owner on demand; nothing watches it automatically, so there is no mechanical check. | Owner re-import and review |
| Authorization for sensitive paths cannot be checked mechanically | Whether a human approved a change to secrets, CI/CD or a protected branch is not observable from the repository | `P2.1`, plus review |
| Fixing the defect instead of the measurement cannot be checked mechanically | It is a discipline of the reviewer, not a property of the tree | Review |

## Rules without a contract

None. Every upstream rule from 1 to 16 serves at least one clause of the credo, and every clause of the credo is carried by at least one rule.

## Changing this file

A clause changes through its own procedure: the credo text in `CORE_RULES.md`, this registry, and a guard that fails when the semantics drift. Changing one without the others is a half-shipped contract.
