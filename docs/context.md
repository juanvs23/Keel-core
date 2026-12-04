# Project Context

## Purpose
Keel-core replaces the massive gentle-ai load of ~24k tokens with an on-demand modular system with clear token budget.

The credo of the project - the direction every rule serves - is the "The point" section of `CORE_RULES.md`, and it is the only statement of intent in this repository. In practice it means: the rules exist so that bad practice has nowhere to hide, and a failing check is a successful measurement - the defect is fixed, never the check (upstream rule 16).

## Ecosystem
- Keel-core: Apache 2.0 modular core, **published publicly** at `https://github.com/juanvs23/Keel-core`. The current work lives on **feat/docs-truth-pass** and awaits the merge decision into `main`.
- xms-keel: **planned** downstream (stable track). Does not exist yet; license undecided.
- coltman-keel: **planned** downstream (recent-features track). Does not exist yet; license undecided.

## Domain Structure
Only the first domain has content; the other three are planned and hold no files, so a fresh checkout does not have their directories.

- **AI Governance** (`skills/ai-governance/`) — **implemented**: cross-project decisions, feedback ledger, remote authorization, compliance
- **Best Practices and Development** — **planned**: condensed dev-governance rules, minimal ODD, work unit commits
- **Security and Pentesting** — **planned**: playbooks by type with explicit authorization and evidence in tests/
- **Advanced Agents** — **planned**: model tiering, bounded loops, risk reviewers

## Implementation status

| Component | State | Evidence |
|---|---|---|
| `CORE_RULES.md` (10 global rules) | Implemented | Present; maps to upstream rules 1, 5, 6, 9, 10, 12, 13, 14, 15, 16 |
| The core credo | Implemented | Five clauses in `CORE_RULES.md`: objective, entry criteria, boundary, default, remedy |
| Gate table | Implemented | `CORE_RULES.md` routes every on-demand unit to the condition that opens it |
| Contract registry | Implemented | `docs/contracts.md` maps each clause to its rules, its verification and its registered gaps |
| Level 1 always-on set | Implemented | `AGENTS.md` + `CORE.md` + `CORE_RULES.md` = 1170 words (`wc -w`), roughly 1.8k tokens; `/cost` measurement pending (`P4.5`) |
| `skills/ai-governance/` content | Implemented | `skills/ai-governance/SKILL.md`, `skills/ai-governance/development-rules.md` (16 rules), `skills/ai-governance/MANIFESTO.md`, 5 templates under `skills/ai-governance/templates/` |
| `live/FEEDBACK-LEDGER.md` | Implemented | Present; Profile A mirror required by upstream rule 12 |
| `persona/PERSONA.template.md` | Partial | Present, but written in Spanish (see Known Issues) |
| `installer/install.sh` | Partial | Dependency check only; installs nothing |
| `skills/ai-governance/SKILL.md` as a loadable skill | Implemented | Frontmatter follows the Agent Skills open standard (`name`, `description`, `license`, `metadata`); guarded by `tests/test_skill_frontmatter.py` |
| `agents/` | Empty | Directory exists, no agent definitions |
| `tools/` | Implemented | `tools/sync-governance-rules.sh`, the only sanctioned way to re-import the rule set |
| Governance rule set | Implemented | One imported copy at `skills/ai-governance/development-rules.md`, pinned by sha256 and guarded by `tests/test_rule_set_integrity.py` |
| `skills/best-practices-development/` | Planned | Declared in `AGENTS.md`; no content — a fresh checkout does not have the directory |
| `skills/security-pentesting/` | Planned | Declared in `AGENTS.md`; no content — a fresh checkout does not have the directory |
| `skills/advanced-development-agents/` | Planned | Declared in `AGENTS.md`; no content — a fresh checkout does not have the directory |
| Test suite / guards | Partial | `tests/` with eight guards (skill frontmatter, rule-set integrity, documented paths, declared domains, named skills, canonical command, declared sources, semantic contradiction), 33 tests; no lint config |
| CI workflow | Implemented | `.github/workflows/guards.yml` runs the suite on every push and pull request; the first public run on **feat/docs-truth-pass** was green, and `main` requires the `Guard suite` check to merge |
| Python toolchain | Implemented | `pyproject.toml` + `uv.lock` + `.python-version`; the canonical command is `bash tools/run-guards.sh` and the only dependency set is declared and locked |
| Distribution (remote, npm package, harness install) | Partial | Public remote at `https://github.com/juanvs23/Keel-core`, with `main` and **feat/docs-truth-pass** pushed and `main` protected; `package.json` still does not exist and the harness installer still installs nothing |

## Vocabulary
- Global core: always active
- Project core: @import per repo
- On-demand skill: loaded on invocation
- Risk: risk line in feature doc
- Upstream owner: the repository that owns a rule set and decides its content. For `ai-governance`, that is `dev-governance-kit`.
- Pinned import: content copied from an upstream owner and stored with the sha256 of the copy that was imported, so local drift is detectable and a re-import is visible in the diff.
- Downstream consumer: a repository that receives the core and integrates it. `xms-keel` and `coltman-keel` are planned downstream consumers; neither exists yet.
- Guard: the check that fails when a contract breaks. A contract without a guard is a registered violation.
- Work unit: a change that lands as one reviewable unit, with its code, tests and docs together.
- Planned: declared in the docs but not implemented in the tree.
- Skill inventory: the table in `docs/roadmap.md` that declares every skill the core has or plans, with the state of each.

## Known Issues
Repository deviations:
- Guard coverage: the suite has eight guards and they cover the skill contract, the rule set, the documented paths, the declared domains, the named skills, the canonical command, the declared sources and one signature of self-contradiction in prose (`tests/test_skill_frontmatter.py`, `tests/test_rule_set_integrity.py`, `tests/test_documented_paths.py`, `tests/test_declared_domains.py`, `tests/test_named_skills.py`, `tests/test_canonical_command.py`, `tests/test_declared_sources.py`, `tests/test_semantic_contradiction.py`). No guard checks a hand-written count (guards, words, templates, commits) against the tree, so those numbers can go stale silently. Execution now exists: the workflow runs on every push and pull request, the first public run was green, and `main` requires the `Guard suite` check before merge. Coverage of the planned domains and agents remains future work because those artifacts do not exist yet. Every gap against the credo is registered in `docs/contracts.md` with its slot.
- `installer/install.sh` only checks dependencies; it installs and wires nothing.
- **No published package or harness installation:** downstream consumption is not possible yet. The public remote and first push are complete; `package.json` does not exist and `installer/install.sh` still installs nothing.
- `persona/PERSONA.template.md` is written in Spanish, against the "Artifact language: English" policy.
- The rule set is pinned, so local drift is detectable, but the upstream itself is not watched: a change upstream is only picked up when the owner re-imports it, and the diff of that re-import is the record.
- `.atl/` is untracked and is not listed in `.gitignore`, so it shows up in `git status`.
- `docs/changelog.md` does not cover every commit: the 2026-11-02 work is compressed into two entries, leaving 10 of its 12 commits without their own entry.
- The always-on split is a recorded deviation from upstream. The imported `skills/ai-governance/development-rules.md` and `skills/ai-governance/MANIFESTO.md` say the sixteen rules are always-on, imported into every session, and not a skill. Keel-core instead condenses ten of them into `CORE_RULES.md` (always-on) and serves the full set on demand through the development gate. The upstream text is pinned and left as imported; this deviation is the record.

Environment issues:
- Pi depends on gentle-engram; migration pending direct Engram integration via MCP
- OpenCode default agent is gentle-orchestrator
- Skill-registry refresh per prompt generates latency

## Tools
Engram, Context7, CodeGraph, dev-governance-kit, uv.

`dev-governance-kit` is the **upstream owner** of the `ai-governance` rules. Keel-core holds one imported copy of them at `skills/ai-governance/development-rules.md`, pinned by the sha256 of the copy that was imported and guarded by `tests/test_rule_set_integrity.py`. The only sanctioned way to change the import is `tools/sync-governance-rules.sh <path-to-dev-governance-kit>`, which takes the upstream path as an argument so the repository carries no machine path.

`uv` owns the Python toolchain: the interpreter version (`.python-version`), the declared dependencies (`pyproject.toml`) and the locked resolution (`uv.lock`). The canonical command is `bash tools/run-guards.sh`, which owns the `uv` invocation so that the documentation and the CI cannot drift from it; there is no manual environment activation and no `pip install`.
