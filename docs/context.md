# Project Context

## Purpose
Keel-core is inspired by gentle-ai and is not part of it. It aims at a much smaller always-on load (gentle-ai loads about 24k tokens) through an on-demand modular system with a clear token budget.

The credo of the project - the direction every rule serves - is the "The point" section of `CORE_RULES.md`, and it is the only statement of intent in this repository. In practice it means: the rules exist so that bad practice has nowhere to hide, and a failing check is a successful measurement - the defect is fixed, never the check (upstream rule 16).

## Ecosystem
- Keel-core: Apache 2.0 modular core, **published publicly** at `https://github.com/juanvs23/Keel-core`. The current work lives on **feat/go-installer-skeleton** and awaits the merge into `main`.
- xms-keel: **planned** fork of the core for another company, identical to it for now. Does not exist yet; license undecided.
- coltman-keel: **planned** fork of the core, the more advanced version and probably the one for sale, identical to it for now. Does not exist yet; license undecided. Both forks must keep the basics and the way the core works.

## Domain Structure
Only the first domain has content; the other four are planned and hold no files, so a fresh checkout does not have their directories.

- **AI Governance** (`skills/ai-governance/`) — **implemented**: cross-project decisions, feedback ledger, remote authorization, compliance
- **Best Practices and Development** — **planned**: condensed dev-governance rules, minimal ODD, work unit commits
- **Security and Pentesting** — **planned**: playbooks by type with explicit authorization and evidence in tests/
- **Advanced Agents** — **planned**: model tiering, bounded loops, risk reviewers
- **Design** — **planned**: design rules, opened on demand

## Implementation status

| Component | State | Evidence |
|---|---|---|
| `CORE_RULES.md` (10 global rules) | Implemented | Present; maps to upstream rules 1, 5, 6, 9, 10, 12, 13, 14, 15, 16 |
| The core credo | Implemented | Five clauses in `CORE_RULES.md`: objective, entry criteria, boundary, default, remedy |
| Gate table | Implemented | `CORE_RULES.md` routes every on-demand unit to the condition that opens it |
| Contract registry | Implemented | `docs/contracts.md` maps each clause to its rules, its verification and its registered gaps |
| Level 1 always-on set | Implemented | `CORE_RULES.md` + persona + feedback ledger, installed by `installer/install.sh`: 1343 words with the templates (`wc -w`), roughly 2.1k tokens; 2987 words with the development machine's live files; `/cost` measurement pending (`P4.5`) |
| `skills/ai-governance/` content | Implemented | `skills/ai-governance/SKILL.md`, `skills/ai-governance/development-rules.md` (16 rules), `skills/ai-governance/MANIFESTO.md`, 5 templates under `skills/ai-governance/templates/` |
| `live/FEEDBACK-LEDGER.md` | Implemented | The ledger template; the installer creates the live ledger from it, outside the clone |
| `persona/PERSONA.template.md` | Implemented | In English; the installer creates the live copy from it |
| `installer/install.sh` | Implemented | Installs the always-on set (`CORE_RULES.md`, persona, feedback ledger, through the pinned `dev-governance-kit` installer), the skills, Context7 and Engram into five harnesses; contract in `installer/README.md`, guarded by `tests/test_installer.py` |
| `skills/ai-governance/SKILL.md` as a loadable skill | Implemented | Frontmatter follows the Agent Skills open standard (`name`, `description`, `license`, `metadata`); guarded by `tests/test_skill_frontmatter.py` |
| `agents/` | Empty | Directory exists, no agent definitions |
| `tools/` | Implemented | `tools/sync-governance-rules.sh`, the only sanctioned way to re-import the rule set |
| Governance rule set | Implemented | One imported copy at `skills/ai-governance/development-rules.md`, pinned by sha256 and guarded by `tests/test_rule_set_integrity.py` |
| `skills/best-practices-development/` | Planned | Declared in `AGENTS.md`; no content — a fresh checkout does not have the directory |
| `skills/security-pentesting/` | Planned | Declared in `AGENTS.md`; no content — a fresh checkout does not have the directory |
| `skills/advanced-development-agents/` | Planned | Declared in `AGENTS.md`; no content — a fresh checkout does not have the directory |
| `skills/design/` | Planned | Declared in `AGENTS.md`; no content — a fresh checkout does not have the directory |
| Test suite / guards | Partial | `tests/` with nine guards (skill frontmatter, rule-set integrity, documented paths, declared domains, named skills, canonical command, declared sources, semantic contradiction, installer), 57 tests (one skipped unless a real kit clone is given); no lint config |
| CI workflow | Implemented | `.github/workflows/guards.yml` runs the suite on every push and pull request; the first public run on **feat/docs-truth-pass** was green, and `main` requires the `Guard suite` check to merge |
| Python toolchain | Implemented | `pyproject.toml` + `uv.lock` + `.python-version`; the canonical command is `bash tools/run-guards.sh` and the only dependency set is declared and locked |
| Distribution (remote, npm package, harness install) | Partial | Public remote at `https://github.com/juanvs23/Keel-core`, with `main` protected, and this branch pushed up to an earlier commit; the installer reaches five harnesses; `package.json` does not exist and downstream forks are forks of this repository (decided 2026-12-07), with no release mechanism yet yet (`P2.5`) |

## Vocabulary
- Global core: always active - `CORE_RULES.md`, the persona and the feedback ledger
- Persona: identity and adaptation to the operator
- Feedback ledger: the operator's feedback, one line per correction or confirmation
- Engram: the memory, reached as an MCP server
- Project core: @import per repo
- On-demand skill: loaded on invocation
- Risk: risk line in feature doc
- Upstream owner: the repository that owns a rule set and decides its content. For `ai-governance`, that is `dev-governance-kit`.
- Pinned import: content copied from an upstream owner and stored with the sha256 of the copy that was imported, so local drift is detectable and a re-import is visible in the diff.
- Downstream fork: a repository that branches from the core for a specific use and must keep the basics and the way the core works. `xms-keel` and `coltman-keel` are the two planned; neither exists yet. The operator decided on 2026-12-07 that they are forks, identical to the core for now.
- Guard: the check that fails when a contract breaks. A contract without a guard is a registered violation.
- Work unit: a change that lands as one reviewable unit, with its code, tests and docs together.
- Planned: declared in the docs but not implemented in the tree.
- Skill inventory: the table in `docs/roadmap.md` that declares every skill the core has or plans, with the state of each.

## Glossary
Proper nouns and project terms the documentation uses. A term that is common English is not listed; the project's own words (global core, persona, feedback ledger, guard, work unit, pinned import) are in the Vocabulary above.

### The Keel ecosystem
| Term | Meaning |
|---|---|
| Keel-core | This repository: the stable core, public under Apache 2.0 |
| `keel` | The installer's command, a Go binary. The name is provisional |
| `xms-keel`, `coltman-keel` | Planned forks of the core, identical to it for now: `xms-keel` for another company, `coltman-keel` the more advanced version, probably for sale. Neither exists yet |
| gentle-ai | A separate project that inspired this one. It is not part of Keel-core, and Keel-core does not depend on it. Some machines still have its files (for example `.atl/`) |
| `dev-governance-kit` | The upstream repository that owns the sixteen development rules, which `skills/ai-governance/` imports |

### Agent harnesses
A harness is the program that runs an AI agent in a terminal or an editor and decides which instruction files it loads. Keel-core connects to five; how each one is reached is in `docs/cli-contract.md`.

| Harness | Command | Notes |
|---|---|---|
| Claude Code | `claude` | Anthropic's. The only one of the five that follows an include inside an included file |
| Codex | `codex` | OpenAI's CLI. It has no include syntax |
| OpenCode | `opencode` | Loads the files listed in the `instructions` of its JSON config, and follows no include |
| Pi | `pi` | Reads its instruction files verbatim, with no include syntax |
| Antigravity CLI | `agy` | Google's. Expands an `@[label](path)` link, not the lines inside the linked file, and reads at most about 24,000 bytes of rules |

### The installed system
| Term | Meaning |
|---|---|
| Hub | `~/.config/keel-core/keel-core.md`: the one file every harness reaches, generated from `CORE_RULES.md` plus a line for each complement |
| Complement | A live file connected to the hub: the persona and the feedback ledger today |
| Live file | A file the agent writes while it works. The installer creates it from a template when it is missing and never overwrites it |
| Managed block | Content between `<!-- governance-kit:ID:begin -->` and `<!-- governance-kit:ID:end -->` in a harness file. The installer owns what is inside and nothing outside it |
| Import, link | The two include syntaxes: an `@path` line (Claude Code) and an `@[label](path)` line (Antigravity CLI) |
| Copy, flattened block | For a harness with no include syntax, a managed block that holds the hub with the complements written into it. It goes stale until the installer runs again |
| Component | One installable piece, declared by a manifest in `components/`. Its kind says how it is delivered: `core`, `persona`, `ledger`, `skill`, `mcp` or `agent` |
| Doctor | `keel doctor`: a read-only diagnosis of an installation; with `--fix` it runs the repairs it can name |
| Bench | The tests that run the installer in a container: a clean machine, and the five real harnesses against a fake model endpoint |

### Tools and standards
| Term | Meaning |
|---|---|
| Engram | The persistent memory the core relies on, reached as an MCP server |
| Context7 | An MCP server that serves current library documentation |
| CodeGraph | A code-navigation tool named in the stack. Keel-core does not install it |
| MCP | Model Context Protocol: how an agent reaches a tool server such as Engram or Context7 |
| Agent Skills | The open standard for a skill's instruction file and its frontmatter, followed by the five harnesses |
| Profile A, Profile B | The capability profiles of rule 6: A reaches persistent memory (and mirrors to the feedback ledger), B falls back to local files |
| ODD | Organic-Driven Development: the upstream kit's name for its way of working (explore in proportion to the size of the problem, track substantial work, implement task by task, close with a verified result). Its condensed form is planned (`P3.1`) |
| E2E | End to end: a test that runs the whole path. Rule 11 says where its evidence goes |
| Credo | The statement of intent at the top of `CORE_RULES.md`, which every rule answers to |
| TUI | The text interface of the installer, built with Bubble Tea |

## Known Issues
Repository deviations:
- Guard coverage: the suite has nine guards and they cover the skill contract, the rule set, the documented paths, the declared domains, the named skills, the canonical command, the declared sources, one signature of self-contradiction in prose and the installer contract (`tests/test_skill_frontmatter.py`, `tests/test_rule_set_integrity.py`, `tests/test_documented_paths.py`, `tests/test_declared_domains.py`, `tests/test_named_skills.py`, `tests/test_canonical_command.py`, `tests/test_declared_sources.py`, `tests/test_semantic_contradiction.py`, `tests/test_installer.py`). No guard checks a hand-written count (guards, words, templates, commits) against the tree, so those numbers can go stale silently. Execution now exists: the workflow runs on every push and pull request, the first public run was green, and `main` requires the `Guard suite` check before merge. Coverage of the planned domains and agents remains future work because those artifacts do not exist yet. Every gap against the credo is registered in `docs/contracts.md` with its slot.
- The persona and the ledger grow with use, and the Level 1 ceiling counts them: with the development machine's live files the always-on set is 2987 words, above 3k tokens. Not yet decided how the ledger stays within the budget.
- **No published release:** a downstream repository is a fork of this one (decided 2026-12-07), but there is no release binary with checksums yet (`P2.5`). `installer/install.sh` installs into the operator's own harnesses, but `package.json` does not exist and no downstream mechanism is chosen.
- The rule set is pinned, so local drift is detectable, but the upstream itself is not watched: a change upstream is only picked up when the owner re-imports it, and the diff of that re-import is the record.
- `.atl/` is untracked and is not listed in `.gitignore`, so it shows up in `git status`. It is not Keel-core's: it is the skill registry that gentle-ai generates (`gentle-ai skill-registry refresh`, last run 2026-11-14), an index of every skill on the machine with absolute paths. It does something only where a harness is configured by gentle-ai to read it (the default Claude Code profile and Codex on this machine tell the agent to read `.atl/skill-registry.md` when present); the Keel profile does not read it. The repository is public and the file holds the machine's paths, so it should not be committed. Ignoring or tracking it is the operator's decision (`P4.2`).
- The always-on split is a recorded deviation from upstream. The imported `skills/ai-governance/development-rules.md` and `skills/ai-governance/MANIFESTO.md` say the sixteen rules are always-on, imported into every session, and not a skill. Keel-core instead condenses ten of them into `CORE_RULES.md` (always-on) and serves the full set on demand through the development gate. The upstream text is pinned and left as imported; this deviation is the record.

Environment issues:
- Pi depends on gentle-engram; migration pending direct Engram integration via MCP
- OpenCode default agent is gentle-orchestrator
- Skill-registry refresh per prompt generates latency
- OpenCode 2 writes MCP servers into the `servers` object inside `mcp`, and still connects entries in the legacy V1 shape (observed on v2.4.4: servers present only as V1 entries are listed as connected). The installer counts a V1 entry as present and adds nothing beside it
- The governance-kit rules blocks in the Codex and Pi rules files carry 15 rules; the pinned set has 16. The kit reports them as drifted, and an installer run refreshes them to the pinned set

## Tools
Engram, Context7, CodeGraph, dev-governance-kit, uv.

`dev-governance-kit` is the **upstream owner** of the `ai-governance` rules. Keel-core holds one imported copy of them at `skills/ai-governance/development-rules.md`, pinned by the sha256 of the copy that was imported and guarded by `tests/test_rule_set_integrity.py`. The only sanctioned way to change the import is `tools/sync-governance-rules.sh <path-to-dev-governance-kit>`, which takes the upstream path as an argument so the repository carries no machine path.

`uv` owns the Python toolchain: the interpreter version (`.python-version`), the declared dependencies (`pyproject.toml`) and the locked resolution (`uv.lock`). The canonical command is `bash tools/run-guards.sh`, which owns the `uv` invocation so that the documentation and the CI cannot drift from it; there is no manual environment activation and no `pip install`.
