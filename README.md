# Keel-core

Modular core of skills and tools for multi-harness: Claude Code, OpenCode, Codex, Pi, Antigravity CLI.

**The credo** - the direction every rule serves - is in [`CORE_RULES.md`](CORE_RULES.md). It is the only statement of intent in this repository.

**Ecosystem**
- `Keel-core` — Published publicly at `https://github.com/juanvs23/Keel-core` under Apache 2.0. The current work lives on **feat/go-installer-skeleton** and awaits the merge into `main`.
- `xms-keel` — a planned fork of the core for another company; identical to the core for now. Does not exist yet.
- `coltman-keel` — a planned fork of the core, the more advanced version and probably the one for sale; identical to the core for now. Does not exist yet. Both must keep the basics and the way the core works.

Downstream consumption is not possible today; see [Current state](#current-state) and `docs/roadmap.md`.

## Domains

1. **AI Governance** (`skills/ai-governance/`) — **implemented**: policies, traceability, remote authorization, cross-project decisions
2. **Best Practices and Development** — **planned**: dev-governance rules, condensed ODD, work units
3. **Security and Pentesting** — **planned**: OWASP playbooks, auth, API, infrastructure with explicit authorization
4. **Advanced Development Agents** — **planned**: model-tiered executors, risk reviewers, loops
5. **Design** — **planned**: design rules, opened on demand like every other module

Only the first domain has content. The other four are declared in `docs/roadmap.md` (Phase 3); they hold no files, and git cannot track an empty directory, so a fresh checkout does not have their directories.

## Token Budget Principle

Level 1 global core <3k tokens, always active: `CORE_RULES.md` (the entry point to every module), the persona (identity and adaptation to the operator) and the feedback ledger. Engram is the memory, reached as an MCP server.
Level 2 per-project core <4k tokens.
Level 3 agents by description only.
Level 4 skills on demand.

Measured: the Level 1 set as installed — `CORE_RULES.md`, the persona and the feedback ledger — is 1343 words with the repository templates (`wc -w`), roughly 2.1k tokens, under the 3k ceiling. The persona and the ledger grow with use: with the live files on the development machine the set is 2987 words, roughly 4.7k tokens, above it. A `/cost` measurement is still pending (roadmap `P4.5`).

## Structure

- `skills/` — on-demand skills by domain (one domain implemented: `skills/ai-governance/`)
- `agents/` — agent definitions per harness (reserved, currently empty)
- `tools/` — helpers: `tools/sync-governance-rules.sh`, the only sanctioned way to re-import the rule set
- `docs/` — context, roadmap, changelog, and `docs/contracts.md`: the clause-to-guard registry
- `persona/` — the persona template: identity and adaptation to the operator
- `live/` — `live/FEEDBACK-LEDGER.md`, the feedback ledger template
- `installer/` — the installer and its contract (`installer/README.md`)

## Current state

Works today:
- The global rule set (`CORE_RULES.md`, 10 condensed rules) and the always-on core files.
- The `ai-governance` skill file: valid Agent Skills frontmatter, so a loader can discover it, plus the 16 upstream rules, templates and manifesto.
- The Profile A feedback ledger (`live/FEEDBACK-LEDGER.md`).
- `bash installer/install.sh` — installs the always-on set (`CORE_RULES.md`, the persona, the feedback ledger), the skills (which carry the full development rules, on demand), Context7 and Engram into Claude Code (CLI and desktop), Codex, OpenCode, Pi and Antigravity CLI, respecting what is already configured (`installer/README.md`).
- Nine guards: the skill frontmatter contract, the rule-set integrity, the documented paths, the declared domains, the named skills, the canonical command, the declared sources, the semantic contradiction check and the installer contract (`tests/`).

Does not work today:
- **Guard coverage**: the guards cover what exists on disk, and they pass. They do not cover the planned domains and agents, because those artifacts do not exist yet. Seven of them are syntactic. The semantic one, added by `P4.7`, reads prose, but only for one signature: one fact listed as both working and not working; it cannot see a stale number or a step described as open after it closed. The installer guard runs the script against stub CLIs, so it cannot prove the real CLIs still accept its flags. A count written by hand in a document (guards, words, templates) is not checked against the tree by any guard.
- **Distribution**: there is no npm package (`package.json` does not exist) and no mechanism for a downstream repository to consume the core (`P2.5`).
- **The four planned domains** and the agent definitions in `agents/`.

The ordered plan to close each gap is `docs/roadmap.md`.

## Tests

```bash
bash tools/run-guards.sh
```

The canonical command, run from the repository root or from anywhere else: the script owns it. It first runs the Go tests of the installer (`go test ./...`), then the guard suite. `uv` resolves the interpreter from `.python-version`, syncs the environment from `pyproject.toml` and `uv.lock`, and runs the suite: there is no manual activation and no `pip install`. The dependency set is declared and locked, so a test never depends on what happens to be installed on a given machine.

The command is written once, in `tools/run-guards.sh`. The documentation points at that script and the CI runs it, so the three cannot drift apart.

Requires Go (the version in `go.mod`), [uv](https://docs.astral.sh/uv/) and Python 3.11+ (`uv python install 3.14` fetches it when the machine lacks it). These tests are the mechanical guard for the contracts this repository ships: a rule with no guard is a promise, not a check.

## Quick start

There is no npm package and no `package.json` in this repository. Clone it and run:

```bash
bash installer/install.sh --dry-run
bash installer/install.sh
```

It installs the always-on set (`CORE_RULES.md`, the persona and the feedback ledger, delivered by the `dev-governance-kit` installer), the skills, the Context7 MCP server and the Engram MCP server (plus the `engram` binary when it is missing) into every harness it detects. It leaves existing servers and rules blocks alone and reports them, backs up every file before changing it, and `--uninstall` removes only what it added. The contract is `installer/README.md`.

Claude Code receives an `@import` of an installed copy of `CORE_RULES.md` (`~/.local/state/keel-core/copies/core-rules.md`), refreshed on every run, so moving, editing or deleting the clone changes nothing a harness loads until the installer runs again. The persona and the ledger are live files outside the clone, created from the templates when missing and never overwritten.

## License

Apache 2.0 for Keel-core (`LICENSE`).

The licenses of the planned forks (`xms-keel`, `coltman-keel`) are undecided and will be recorded when those repositories exist. The core's Apache 2.0 license allows commercial and closed forks as long as the license and its notices are kept.
