# Project Context

## Purpose
Keel-core replaces the massive gentle-ai load of ~24k tokens with an on-demand modular system with clear token budget.

The credo of the project - the direction every rule serves - is the "The point" section of `CORE_RULES.md`, and it is the only statement of intent in this repository. In practice it means: the rules exist so that bad practice has nowhere to hide, and a failing check is a successful measurement - the defect is fixed, never the check (upstream rule 16).

## Ecosystem
- Keel-core: Apache 2.0 modular core. In development, **not published**: no git remote is configured.
- xms-keel: **planned** downstream (stable track). Does not exist yet; license undecided.
- coltman-keel: **planned** downstream (recent-features track). Does not exist yet; license undecided.

## Domain Structure
Only the first domain has content; the other three are empty directories.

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
| Level 1 always-on set | Implemented | `AGENTS.md` + `CORE.md` + `CORE_RULES.md` = 1134 words, roughly 1.8k tokens; `/cost` measurement pending (`P4.5`) |
| `skills/ai-governance/` content | Implemented | `skills/ai-governance/SKILL.md`, `skills/ai-governance/development-rules.md` (16 rules), `skills/ai-governance/MANIFESTO.md`, 6 templates under `skills/ai-governance/templates/` |
| `live/FEEDBACK-LEDGER.md` | Implemented | Present; Profile A mirror required by upstream rule 12 |
| `persona/PERSONA.template.md` | Partial | Present, but written in Spanish (see Known Issues) |
| `installer/install.sh` | Partial | Dependency check only; installs nothing |
| `skills/ai-governance/SKILL.md` as a loadable skill | Implemented | Frontmatter follows the Agent Skills open standard (`name`, `description`, `license`, `metadata`); guarded by `tests/test_skill_frontmatter.py` |
| `agents/` | Empty | Directory exists, no agent definitions |
| `tools/` | Empty | Directory exists, no helpers |
| `skills/best-practices-development/` | Planned | Declared in `AGENTS.md`; directory is empty — git cannot track an empty directory |
| `skills/security-pentesting/` | Planned | Declared in `AGENTS.md`; directory is empty — git cannot track an empty directory |
| `skills/advanced-development-agents/` | Planned | Declared in `AGENTS.md`; directory is empty — git cannot track an empty directory |
| Test suite / guards | Partial | `tests/` with one guard (the skill frontmatter contract); no CI, no lint config |
| Python toolchain | Implemented | `pyproject.toml` + `uv.lock` + `.python-version`; `uv run` is the canonical command and the only dependency set is declared and locked |
| Distribution (remote, npm package, harness install) | Planned | `git remote -v` is empty; no `package.json` |

## Vocabulary
- Global core: always active
- Project core: @import per repo
- On-demand skill: loaded on invocation
- Risk: risk line in feature doc
- Upstream owner: the repository that owns a rule set and decides its content. For `ai-governance`, that is `dev-governance-kit`.
- Downstream consumer: a repository that receives the core and integrates it. `xms-keel` and `coltman-keel` are planned downstream consumers; neither exists yet.
- Guard: the check that fails when a contract breaks. A contract without a guard is a registered violation.
- Work unit: a change that lands as one reviewable unit, with its code, tests and docs together.
- Planned: declared in the docs but not implemented in the tree.

## Known Issues
Repository deviations:
- The 16-rule set exists in three byte-identical copies: `skills/ai-governance/development-rules.md`, `skills/ai-governance/templates/development-rules.md` and the upstream `dev-governance-kit/templates/development-rules.md`. There is no sync script, so drift would be silent.
- Partial guard coverage: the skill frontmatter contract is guarded (`tests/test_skill_frontmatter.py`), but the declared domains, the documented paths, the named skills and the duplicated rule sets are not. Every gap against the credo is registered in `docs/contracts.md` with its slot.
- `installer/install.sh` only checks dependencies; it installs and wires nothing.
- No git remote and no published package: downstream consumption is not possible yet.
- `persona/PERSONA.template.md` is written in Spanish, against the "Artifact language: English" policy.
- `skills/ai-governance/SKILL.md` hardcodes an absolute machine path (`/mnt/1TB/proyects/xms/dev-governance-kit`) in its "Source of truth" line.
- `.atl/` is untracked and is not listed in `.gitignore`, so it shows up in `git status`.
- `docs/changelog.md` does not cover every commit: the 2026-11-02 work is compressed into two entries, leaving 11 commits without their own entry.
- The Profile A dual-write cross-reference (external memory + `live/FEEDBACK-LEDGER.md`) is stated in upstream rule 12 but was missing from `CORE_RULES.md` rule 6; it is now present.

Environment issues:
- Pi depends on gentle-engram; migration pending direct Engram integration via MCP
- OpenCode default agent is gentle-orchestrator
- Skill-registry refresh per prompt generates latency

## Tools
Engram, Context7, CodeGraph, dev-governance-kit, uv.

`dev-governance-kit` is the **upstream owner** of the `ai-governance` rules; Keel-core currently holds a manual copy of them, with no automated synchronization.

`uv` owns the Python toolchain: the interpreter version (`.python-version`), the declared dependencies (`pyproject.toml`) and the locked resolution (`uv.lock`). The canonical command is `uv run python -m unittest discover -s tests -v`; there is no manual environment activation and no `pip install`.
