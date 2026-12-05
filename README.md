# Keel-core

Modular core of skills and tools for multi-harness: Claude Code, OpenCode, Codex, Pi, Antigravity CLI.

**The credo** - the direction every rule serves - is in [`CORE_RULES.md`](CORE_RULES.md). It is the only statement of intent in this repository.

**Ecosystem**
- `Keel-core` — Published publicly at `https://github.com/juanvs23/Keel-core` under Apache 2.0. The current work lives on **feat/docs-truth-pass** and awaits the merge decision into `main`.
- `xms-keel` — planned downstream (stable track). Does not exist yet.
- `coltman-keel` — planned downstream (recent-features track). Does not exist yet.

Downstream consumption is not possible today; see [Current state](#current-state) and `docs/roadmap.md`.

## Domains

1. **AI Governance** (`skills/ai-governance/`) — **implemented**: policies, traceability, remote authorization, cross-project decisions
2. **Best Practices and Development** — **planned**: dev-governance rules, condensed ODD, work units
3. **Security and Pentesting** — **planned**: OWASP playbooks, auth, API, infrastructure with explicit authorization
4. **Advanced Development Agents** — **planned**: model-tiered executors, risk reviewers, loops

Only the first domain has content. The other three are declared in `docs/roadmap.md` (Phase 3); their directories exist but hold no files, and git cannot track an empty directory.

## Token Budget Principle

Level 1 global core <3k tokens, always active.
Level 2 per-project core <4k tokens.
Level 3 agents by description only.
Level 4 skills on demand.

Measured: the Level 1 set (`AGENTS.md` + `CORE.md` + `CORE_RULES.md`) is 1197 words (`wc -w`), roughly 1.9k tokens — under the 3k ceiling. A `/cost` measurement before and after loading it is still pending (roadmap `P4.5`).

## Structure

- `skills/` — on-demand skills by domain (one domain implemented: `skills/ai-governance/`)
- `agents/` — agent definitions per harness (reserved, currently empty)
- `tools/` — helpers: `tools/sync-governance-rules.sh`, the only sanctioned way to re-import the rule set
- `docs/` — context, roadmap, changelog, and `docs/contracts.md`: the clause-to-guard registry
- `persona/` — persona template for the operator's voice
- `live/` — `live/FEEDBACK-LEDGER.md`, the Profile A memory mirror
- `installer/` — the installer and its contract (`installer/README.md`)

## Current state

Works today:
- The global rule set (`CORE_RULES.md`, 10 condensed rules) and the always-on core files.
- The `ai-governance` skill file: valid Agent Skills frontmatter, so a loader can discover it, plus the 16 upstream rules, templates and manifesto.
- The Profile A feedback ledger (`live/FEEDBACK-LEDGER.md`).
- `bash installer/install.sh` — installs the development rules, Context7 and Engram into Claude Code (CLI and desktop), Codex, OpenCode, Pi and Antigravity CLI, respecting what is already configured (`installer/README.md`).
- Nine guards: the skill frontmatter contract, the rule-set integrity, the documented paths, the declared domains, the named skills, the canonical command, the declared sources, the semantic contradiction check and the installer contract (`tests/`).

Does not work today:
- **Guard coverage**: the guards cover what exists on disk, and they pass. They do not cover the planned domains and agents, because those artifacts do not exist yet. Seven of them are syntactic. The semantic one, added by `P4.7`, reads prose, but only for one signature: one fact listed as both working and not working; it cannot see a stale number or a step described as open after it closed. The installer guard runs the script against stub CLIs, so it cannot prove the real CLIs still accept its flags. A count written by hand in a document (guards, words, templates) is not checked against the tree by any guard.
- **Distribution**: there is no npm package (`package.json` does not exist), no mechanism for a downstream repository to consume the core (`P2.5`), and the installer does not install the always-on core files or skills (`P2.7`).
- **The three planned domains** and the agent definitions in `agents/`.

The ordered plan to close each gap is `docs/roadmap.md`.

## Tests

```bash
bash tools/run-guards.sh
```

The canonical command, run from the repository root or from anywhere else: the script owns it. `uv` resolves the interpreter from `.python-version`, syncs the environment from `pyproject.toml` and `uv.lock`, and runs the suite: there is no manual activation and no `pip install`. The dependency set is declared and locked, so a test never depends on what happens to be installed on a given machine.

The command is written once, in `tools/run-guards.sh`. The documentation points at that script and the CI runs it, so the three cannot drift apart.

Requires [uv](https://docs.astral.sh/uv/) and Python 3.11+ (`uv python install 3.14` fetches it when the machine lacks it). These tests are the mechanical guard for the contracts this repository ships: a rule with no guard is a promise, not a check.

## Quick start

There is no npm package and no `package.json` in this repository. Clone it and run:

```bash
bash installer/install.sh --dry-run
bash installer/install.sh
```

It installs the pinned development rules (delivered by the `dev-governance-kit` installer, which owns them), the Context7 MCP server and the Engram MCP server (plus the `engram` binary when it is missing) into every harness it detects. It leaves existing servers and rules blocks alone and reports them, backs up every file before changing it, and `--uninstall` removes only what it added. The contract is `installer/README.md`.

Claude Code receives an `@import` of the rules file in this clone, so moving or deleting the clone breaks that import: re-run the installer from the new location.

## License

Apache 2.0 for Keel-core (`LICENSE`).

The licenses of the planned downstream repositories (`xms-keel`, `coltman-keel`) are undecided and will be recorded when those repositories exist.
