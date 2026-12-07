# Roadmap

## Legend

| State | Meaning |
|---|---|
| Done | Landed in the repository and verifiable on disk |
| Next | The next work units to take, in order |
| Planned | Declared, with a step ID, but not started |
| Blocked | Cannot proceed because of an external dependency (not a roadmap deliverable) |

## How to read this roadmap

- Every step has an ID (`P<phase>.<n>`) that never changes, so a later document can cite a step without ambiguity.
- Every step is small enough to land as **one commit**: code, its guard test and its docs together, or nothing.
- Acceptance criteria are written to be checked by a command or by reading one file, not by opinion.
- `Depends on` lists the step IDs that must land first. A step with no dependency can start today.
- A step is `Done` only when its acceptance criterion is checkable on disk.

## Status Overview

**Completed**: repository rename to Keel-core and Apache 2.0 license; documentation in English; the AI Governance domain imported from `dev-governance-kit` (16 rules, 5 templates, manifesto); persona system at `persona/PERSONA.template.md`; `CORE.md` and `CORE_RULES.md` created; `live/FEEDBACK-LEDGER.md` created for Profile A; installer scaffold `installer/install.sh`; Engram memory saved via CLI; the 2026-11-13 documentation honesty pass (Phase 0); Phase 1 steps `P1.1` (frontmatter), `P1.4` (test runner), `P1.5` (frontmatter guard), `P1.2` (rule-set ownership), `P1.3` (single source of truth for the rules), `P1.9` (no duplicated rule sets), `P1.8` (documented paths), `P1.6` (declared domains), `P1.7` (named skills), `P1.10` (CI workflow) and `P1.11` (sources of record); the core credo landed as the single statement of intent, with the gate table (`P1.12`) and the contract registry (`P1.13`); Phase 4 steps `P4.3` (machine paths) and `P4.7` (semantic contradiction guard); Phase 2 steps `P2.9` (the single entry point, in Go) and `P2.12` (restore and undo, in Go), `P2.2` (installer contract), `P2.3` (Claude Code), `P2.4` (the other harnesses, plus Antigravity CLI) and `P2.7` (the always-on core and the skills).

**Active**: Phase 2 - Distribution. The Phase 1 work on disk is complete, and publication is done: Keel-core is public at `https://github.com/juanvs23/Keel-core` under Apache 2.0, with `main` and **feat/docs-truth-pass** pushed and `main` protected. The remaining delivery decision is to merge **feat/docs-truth-pass** into `main` through a pull request. The installer is done (`P2.2`–`P2.4`, `P2.7`); the next technical step is `P2.5`, the consumption mechanism.

**Blocked**: none.

## Distribution

| Repo | Role | State |
|---|---|---|
| Keel-core | Stable core, Apache 2.0 | Published publicly at `https://github.com/juanvs23/Keel-core` under Apache 2.0; the current work is on **feat/docs-truth-pass**, awaiting the merge decision into `main` |
| xms-keel | Downstream, stable track | Planned, does not exist |
| coltman-keel | Downstream, recent-features track | Planned, does not exist |

---

## Phase 0 - Declaration honesty (Done)

Goal: every statement in the repository's own documentation is true as of the tree it describes.

Files changed in this work unit:

| File | Correction |
|---|---|
| `README.md` | Ecosystem publication state recorded; domains marked implemented/planned; empty `agents/` and `tools/` marked reserved; `npm run setup` removed; "Current state" section added |
| `AGENTS.md` | Three contentless domains moved to "Planned"; delegation roles marked Planned; harness paths marked as installer targets |
| `CORE.md` | Measured always-on size; levels and domains given real states; `skills/ai-governance/SKILL.md` frontmatter gap stated; integration no longer claims submodule/npm consumption; `persona/` declared a global component |
| `CORE_RULES.md` | Development Gate rewritten against the real mapping; `skills/best-practices-development/*` reference removed; Profile A dual-write cross-reference added to rule 6 |
| `installer/README.md` | "Installs missing components" removed; explicit list of what the script does and does not do |
| `docs/context.md` | Implementation status table; five vocabulary terms added; ten deviations recorded as Known Issues |
| `docs/roadmap.md` | Replaced with this itemized, per-step plan |
| `docs/changelog.md` | Entry for this work unit added at the top |

Two deviations were deliberately **not** fixed here (they are code/artifact changes, not documentation): the missing frontmatter in `skills/ai-governance/SKILL.md` (`P1.1`) and the duplicated rules file (`P1.3`).

---

## Phase 1 - Make the rules checkable and the skill loadable

Goal: the rules can be checked against reality, and the one skill that exists becomes loadable. A check is evidence, not enforcement: it reports, it does not approve.

**Rule for this phase**: every guard test lands GREEN in the same work unit as the change it protects. A test that ships red, or that ships without the change it guards, is not a deliverable. And when a guard fails, the defect is fixed, never the assertion: a guard is a measurement, and redrawing a measurement to make it green is the same defect as a fact without a source (upstream rule 16).

| ID | Title | What | Why | Acceptance | Files | Depends on | State |
|---|---|---|---|---|---|---|---|
| P1.1 | Frontmatter for the governance skill | Add YAML frontmatter to the governance skill following the Agent Skills open standard: `name` (matching the directory name), `description` (stating what the skill does and when it applies), `license`, and the repository's own `status`, `contract` and `tools` keys under `metadata`, where the standard puts non-standard metadata. | Without frontmatter no skill loader can find the only skill that exists. | A parser reads `name` and `description`, and the description states when the skill must be loaded. | `skills/ai-governance/SKILL.md` | - | Done |
| P1.2 | Record rule-set ownership | Write down that upstream `dev-governance-kit` owns the 16-rule set and Keel-core consumes it as an import, and name the drift-detection mechanism: a pinned sha256 plus a sync script. | The copy was manual and the ownership implicit, so drift would be silent. | The decision is written in `docs/context.md` and `skills/ai-governance/SKILL.md`, with the mechanism named, and the upstream path is nowhere in the repository. | `docs/context.md`, `docs/contracts.md`, `skills/ai-governance/SKILL.md` | - | Done |
| P1.3 | Single source of truth for the rules | Remove the byte-identical duplicate rules file and pin the import: one copy at `skills/ai-governance/development-rules.md`, a `skills/ai-governance/development-rules.sha256` recording the imported content, and `tools/sync-governance-rules.sh` as the only sanctioned way to re-import. | Two copies of one rule set is one rule with no owner. | Exactly one source of truth inside the repo, plus a deterministic drift check. | `skills/ai-governance/development-rules.md`, `skills/ai-governance/development-rules.sha256`, `tools/sync-governance-rules.sh`, `tests/test_rule_set_integrity.py` | P1.2 | Done |
| P1.4 | Test runner skeleton | Create `tests/` and declare the canonical command, with the interpreter pinned in `.python-version` and the dependencies declared in `pyproject.toml` and locked in `uv.lock`. | Every guard in this phase needs a runner, and a runner whose dependencies depend on the machine is a guard that fails for the wrong reason. | The command runs from the repository root and reports zero failures on the fixed tree. | `tests/`, `pyproject.toml`, `uv.lock`, `.python-version`, `README.md` | - | Done |
| P1.5 | Guard: skill frontmatter | Assert that every skill file under `skills/` has valid frontmatter with `name` and `description`. | Prevents the current defect from recurring silently. | The test fails when a frontmatter block is removed and passes when it is restored. | `tests/` | P1.1, P1.4 | Done |
| P1.6 | Guard: declared domains | Assert that every domain declared `Implemented` in `AGENTS.md` exists and holds at least one file; that a domain declared `Planned` may be absent — git cannot track an empty directory, so a fresh checkout does not have it — and holds no files when it is present; and that every directory under `skills/` holding files is declared. | The three planned domains were declared without content and nothing checked the declaration against the tree. A guard that demanded the directory to exist would fail on every fresh checkout, and a guard that fails on a clean clone is a guard that gets disabled. | Adding a domain folder that holds files without declaring it fails the test; emptying an implemented domain fails it; marking a domain that holds content as planned fails it too. | `tests/test_declared_domains.py`, `AGENTS.md` | P1.4 | Done |
| P1.7 | Guard: named skills | Assert that every skill the roadmap names exists on disk or is marked `Planned`: the skill inventory - a table with a `Skill` column - declares every skill the core has or plans, and a skill named in the prose of a roadmap row must exist unless that row marks it planned. | The old roadmap named twelve skills that never existed. A name without a skill behind it is a promise written in a table, and a promise in a table is how a plan starts lying. | Naming a skill that does not exist without the `Planned` marker fails the test; a skill that exists on disk and the inventory does not declare fails it too. | `tests/test_named_skills.py`, `docs/roadmap.md` | P1.4 | Done |
| P1.8 | Guard: documented paths | Assert that every path named in `README.md`, `AGENTS.md`, `CORE.md`, `CORE_RULES.md`, `installer/README.md` and `docs/*.md` resolves on disk, unless the line that names it marks it absent; `docs/changelog.md` is out of scope because it records what used to be. | This is the mechanical guard for rule 4, "docs must not lie", and the proof that the gate points to something real. The absence markers are the words the repository already uses - planned, reserved, empty, untracked, removed - plus a negation right before the token. | Breaking a path that is not marked absent fails the test; a path marked absent, a placeholder, a home path or a URL does not; the suite is green on a fresh checkout, where only git-tracked paths exist. | `tests/test_documented_paths.py` | P1.4 | Done |
| P1.9 | Guard: no duplicated rule sets | Assert that no two files under `skills/` are byte-identical copies of the same upstream rule set. | The duplication is the defect this phase removes. | Reintroducing the duplicate fails the test. | `tests/test_rule_set_integrity.py` | P1.3, P1.4 | Done |
| P1.10 | CI workflow | Add a workflow that runs the guard suite on every push and on every pull request, through the script that owns the command, and give that command a single owner so the documentation and the CI cannot drift apart. | A guard that only runs locally is a guard that silently stops running. And a command written in three documents plus a workflow is a rule with no owner: one of the copies is eventually wrong, and the wrong one is the one the CI runs. | The workflow runs the suite and fails the check when the suite fails; the canonical command is written once, in `tools/run-guards.sh`, and a guard fails if any document or workflow repeats it. The workflow now runs on GitHub Actions, and branch protection requires its `Guard suite` check before a change can merge into `main`. | `.github/workflows/guards.yml`, `tools/run-guards.sh`, `tests/test_canonical_command.py` | P1.4, P1.5, P1.6, P1.7, P1.8, P1.9 | Done |
| P1.11 | Sources of record | Every skill that relies on an external standard declares it under a `## Sources` heading with its URL, and a guard asserts that every URL appearing in a skill body is listed in that heading. | Rule 2 says to check current sources instead of trusting memory. A source that is not written down is a source that will be recalled from memory next time, and memory is exactly what rule 2 forbids. | Each shipped skill has a `## Sources` section, and adding a URL to a skill body without listing it there fails the guard. | `skills/ai-governance/SKILL.md`, `tests/test_declared_sources.py` | P1.4 | Done |
| P1.12 | Gate table in the core | Replace the file list of the Development Gate with a routing table: every on-demand unit, the condition that opens it, and what it delivers. | A gate that only points can be skipped in silence; a gate with a table is cheap to follow. | The table lists every on-demand unit in the repository with its trigger, and every path it names resolves on disk. | `CORE_RULES.md` | P1.4 | Done |
| P1.13 | Contract registry | Create `docs/contracts.md`: every clause of the credo mapped to the rules that carry it, the guard that verifies it, and the gaps registered with their slots. | A term with no verification is a wish, and an unregistered gap is a hidden one. | Every clause has a row, every gap is registered with a slot, and all sixteen upstream rules appear in at least one row. | `docs/contracts.md`, `docs/roadmap.md` | P1.12 | Done |

**Exit criteria**: the canonical test command runs green on the fixed tree **and on a fresh checkout** — git cannot track an empty directory, so a guard that only passes in a working tree is a guard that gets disabled — every guard fails when the change it protects is reverted, the CI workflow runs that command on every push, and every clause of the credo has a row in the contract registry with its verification or its registered gap.

The workflow now executes on GitHub Actions, and branch protection requires its `Guard suite` check on `main`. The current work is on **feat/docs-truth-pass** and has not been merged into `main`; the fresh checkout is still checked locally.

---

## Phase 2 - Distribution

Goal: the core can actually reach a harness.

| ID | Title | What | Why | Acceptance | Files | Depends on | State |
|---|---|---|---|---|---|---|---|
| P2.1 | Decide the publication target | Record the publication decision (public, Apache 2.0), create the public remote and push both branches. | The repository had never been published, so nothing downstream could pull it and the CI workflow had nothing to execute. | The decision is recorded in the repository's own documentation; the public remote exists at `https://github.com/juanvs23/Keel-core` with `main` and **feat/docs-truth-pass** pushed; GitHub detects Apache-2.0 from the repository's own `LICENSE`; the first CI run is green; and branch protection on `main` requires the `Guard suite` check. | `docs/roadmap.md`, `docs/context.md`, `docs/contracts.md`, `docs/changelog.md`, `README.md`, `CORE.md` | P1.2 | Done |
| P2.2 | Define the installer contract | Write down what the installer does: the development rules (delivered by the pinned `dev-governance-kit` installer, their owner), Context7 and Engram, into each detected harness, respecting existing configuration, with backups, dry run and uninstall. | The script's contract was a single sentence that was wrong. | The contract is written in `installer/README.md` and the script matches it, checked by `tests/test_installer.py`. | `installer/README.md`, `installer/install.sh`, `tests/test_installer.py` | - | Done |
| P2.3 | Install into Claude Code | Implement the installer for Claude Code first, CLI and desktop, which share their configuration, honoring `CLAUDE_CONFIG_DIR`. The always-on core files moved to `P2.7`. | Claude Code is the primary harness named in the stack. | Running it on a clean environment produces the expected files, and running it twice changes nothing; checked in a temporary home by `tests/test_installer.py`. | `installer/install.sh` | P2.2, P2.1 | Done |
| P2.4 | Extend to the other harnesses | Extend the installer to OpenCode, Codex, Pi and Antigravity CLI. | The core claims multi-harness support. | Each harness target has a test or a documented manual verification. | `installer/install.sh`, `installer/README.md` | P2.3 | Done |
| P2.5 | Choose the runtime and the consumption mechanism | **Runtime decided by the operator on 2026-12-06: the installer is a Go binary and its TUI uses Bubble Tea**, shipped as one release binary per platform with checksums. Still to decide and implement: how downstream repos consume the core (git submodule, package or script) on top of it, ~~what happens to the Node requirement of the pinned `dev-governance-kit`~~ **decided by the operator on 2026-12-07: the Go installer delivers the rules itself, so Node is not required**; the kit's two strategies (managed block, `@` import) are ported byte for byte in `internal/deliver`, and the delivery is data (a strategy per harness, an ID per component) so a component added later, including one Keel-core did not write, needs a manifest and no new code. Still open: how a third-party component is trusted and verified (the operator will decide it later). | Downstream consumption is impossible without one working mechanism. The runtime was chosen on measurement (the binary needs nothing installed on the user machine; startup 3 ms against 26 to 355 ms for the Node and Python stacks tried; Engram and Context7 need no runtime either) and not on the code that exists, which will be rewritten. | The runtime decision is recorded here and in `docs/cli-contract.md`; one consumption mechanism is implemented and documented end to end. | `installer/`, `docs/context.md`, `docs/cli-contract.md` | P2.1 | Planned |
| P2.6 | Declare the downstream contracts | Define what `xms-keel` and `coltman-keel` receive and at which cadence (stable releases versus recent features). | The ecosystem promise is undefined and both repos do not exist. | The contract is written in `docs/context.md`. | `docs/context.md` | P2.5 | Planned |
| P2.7 | Install the always-on set and the skills | Extend the installer to deliver the always-on set - `CORE_RULES.md`, the persona and the feedback ledger - and the shipped skills; the full development rules move to the `ai-governance` skill, on demand. | The core is the entry point to every module: what is always loaded must be small, and the rest must open by activity. | Each harness loads the always-on set and the `ai-governance` skill after one run, checked by `tests/test_installer.py`. | `installer/install.sh`, `installer/README.md`, `CORE_RULES.md`, `tests/test_installer.py` | P2.4 | Done |
| P2.8 | Deliver the core from an installed copy | The installer copies `CORE_RULES.md` to `~/.local/state/keel-core/copies/core-rules.md` on every run and points every harness at that copy, never at the clone. An import of the clone's own file is reported and left alone. | The core was imported live from the clone, so any edit to `CORE_RULES.md` changed the operator's active rules in every session, and the product under construction was wired to the vehicle that builds it. | No path of the clone reaches a harness; a stale copy is refreshed on the next run; a direct import of the clone is reported and never removed; checked by `tests/test_installer.py`, and the new tests fail against the previous installer. | `installer/install.sh`, `installer/README.md`, `tests/test_installer.py` | P2.7 | Done |
| P2.9 | Single entry point `~/.config/keel-core/keel-core.md` | Generate `~/.config/keel-core/keel-core.md` from `CORE_RULES.md` plus a connections section (persona, ledger), and point every harness at that one file by its own mechanism. The migration of an existing setup is assisted, not done by the installer. **Done on 2026-12-07 in the Go installer** (`keel install`): the hub is generated from the core plus one relative line per complement; each detected harness is connected to it the way it can be (import, `@[label](path)` link, an `instructions` entry, or a managed block with a copy); a complement added later changes the hub and no harness that imports it; `doctor` reports the earlier three-entry model (`old-entry`) and the installer never removes it. Checked by Go tests and by a run in an isolated home with the five harnesses. The shell installer still installs the earlier model and is not changed. | Three separate entries per harness load the same content twice when they coexist, and nothing says what the core is. One entry point is what every complement connects to. | Each harness imports `~/.config/keel-core/keel-core.md` and nothing else of Keel-core; the installer reports the old entries and never removes them; checked by `tests/test_installer.py`. | `installer/install.sh`, `installer/README.md`, `docs/cli-contract.md`, `tests/test_installer.py` | P2.8, P2.10, P2.16 | Done |
| P2.10 | `doctor` | A read-only diagnosis of an installation: missing or stale copies, broken imports, duplicate entries, files over a harness size limit. Each finding carries a typed remedy and the exit codes of the contract. **Landed on 2026-12-07 (Go):** backup checks and installation checks (`hub-missing`, `hub-stale`, `import-broken`, `entry-missing`, `entry-stale`, `live-missing`, `old-entry`, `duplicate-entry`, `legacy-rules`), typed remedies, and a test that doctor writes nothing. The size limit was added the same day for the harness whose cut was measured (Antigravity); the others cut nothing up to 154 KB. Not done: the checks of the single entry point as a whole are in; what remains is the ledger budget itself (`P2.15`). | An install that fails silently is the failure the core forbids declaring late. The operator and a model both need one command that names what is wrong. | A mutation of each checked condition fails a test; the exit codes match the contract; the command changes nothing. | `installer/`, `docs/cli-contract.md`, `tests/` | P2.16 | Planned |
| P2.11 | `doctor --fix` | Repair what `doctor` named and has a typed remedy, with a backup before every write. A finding without a remedy is reported, never guessed. **Landed on 2026-12-07 (Go):** `keel doctor --fix [--yes]` shows the plan, asks, runs only the commands on a fixed list (today `keel install`), takes one backup and checks again; a `manual` remedy is never run. Stays Planned because the remedy set will grow with `P2.9` and each new remedy needs its own fixture. | Diagnosis without repair leaves the operator to edit config files by hand. | Each remedy is tested against a broken fixture and leaves a backup; a finding without a remedy changes nothing. | `installer/`, `tests/` | P2.10 | Planned |
| P2.12 | `restore` and undo of a failed install | `restore --list **Landed on 2026-12-07 (Go):** `keel restore --list | latest | ID` (`--dry-run`, `--json`), one backup operation per install, uninstall or repair, and a failure undoes every harness; the limits are written in `docs/cli-contract.md` (Rollback). The shell installer keeps its own sibling `.keel-bak` copies until the Go installer replaces it. | latest | <id>` over the existing backups, and a failed install undoes the steps that succeeded, in reverse order. | Backups exist today but nothing uses them; a half-applied install is worse than none. | A forced failure mid-run leaves the harness files as before; `restore` returns a tampered file to its backup; documented limits (no locking, restore not atomic) stated. | `installer/`, `tests/` | P2.16 | Done |
| P2.13 | Components, presets and the guided flow | Select components (`minimal`, `standard`, `full`) and run the same plan through two interfaces: guided for the operator, non-interactive with exit codes for a model. | The operator wants tailored installs and a process an AI can drive without a human at the prompt. | The same selection gives the same result in both interfaces; each preset is checked against the always-on size it declares. | `installer/`, `installer/README.md`, `docs/cli-contract.md`, `tests/` | P2.16 | Planned |
| P2.14 | Update path | `update` brings the installed copies and the pinned dependencies to a newer release, verified before it writes, with the rollback of `P2.12`. | A kit that installs but cannot be improved drifts; the operator asked for a path of update and improvement. | An update from the previous release is tested, refuses an unverified payload, and can be undone. | `installer/`, `tests/`, `docs/cli-contract.md` | P2.5, P2.12 | Planned |
| P2.15 | Memory tiers and the ledger budget | Decide append-only versus replace-in-place for standing rules, how the ledger stays under the Antigravity and Codex limits, and which part moves to the episodic tier (Engram). Move, never delete, one entry at a time, with a backup. | The ledger grows with use and the always-on set already measures above its ceiling. | The decision is recorded with the measured sizes; the chosen policy is enforced by a guard on the always-on size. | `docs/cli-contract.md`, `tests/`, the live ledger (operator-owned) | P2.16 | Planned |
| P2.16 | Packaged installer in Go | A Go module that builds one binary for Linux, macOS and Windows with the commands of the contract (`install`, `doctor`, `restore`, `update`), components declared as manifests loaded at run time (so adding one does not need a rebuild), and a Bubble Tea TUI that picks components and configures the voice of the companion agent. The binary and its manifests are the installer; the current `installer/install.sh` is replaced, not ported line by line. **Skeleton landed on 2026-12-06** (`cmd/keel/`, `internal/`, `components/`): `doctor`, `plan` and `tui` over three manifests, six cross-compiled targets built without CGO. Not done: `install`, `restore`, `update`, real harness detection, release checksums, and running the binaries on macOS and Windows. **Also landed on 2026-12-07:** `keel harnesses`, `keel install` and `keel uninstall` around one central hub, `keel-core.md` (the block and removal strategies are identical to the kit's engine, checked against it), `keel restore`, and the doctor checks. A clean-machine bench in Docker (`tools/test-clean-env.sh`, 52 checks) runs the installer end to end. Skills landed on 2026-12-07 (two measured directories, the shell's ownership mark). Still missing: Context7 and Engram, `update`, release checksums, and the run on macOS and Windows. | The installation system is the strongest part of the product and the components are little code; it needs a runtime of its own, checksummed releases and one plan that the TUI and a non-interactive model run alike. | `go build` produces the three binaries; a manifest added without rebuilding appears in the TUI and in `doctor`; the same plan gives the same result through the TUI and non-interactively; tests are written for the new contract, not carried over from the shell installer. | `installer/` (to be restructured), `docs/cli-contract.md`, `docs/roadmap.md` | P2.5 | Planned |

**Exit criteria**: a clean environment can install the core into a harness, and a downstream repository can consume it using one documented mechanism.

---

## Phase 3 - Domains and agents

Goal: the four planned domains become real, cheapest value first.

| ID | Title | What | Why | Acceptance | Files | Depends on | State |
|---|---|---|---|---|---|---|---|
| P3.1 | `best-practices-development` | Build the domain from the condensed ODD, work-unit commits and the development-rules core. It must include one further unit, **Planned** and not yet built: `semantic-doc-review` — the practice of checking that a document does not contradict itself in prose, which the syntactic guards cannot see (see `P4.7` for the live instance of that gap). | It is the closest to the upstream kit, so it delivers value with the least new design. | The domain has a skill file with valid frontmatter, a documented scope, and at least one guard test. The `semantic-doc-review` unit is named as Planned in the row and absent from disk until it lands. | `skills/best-practices-development/` | P1.1, P1.4 | Planned |
| P3.2 | `advanced-development-agents` | Build the domain covering model tiering, bounded loops and risk reviewers. | The delegation section of `AGENTS.md` needs a domain to hang on. | Same criteria as P3.1, plus the model-tier table is written down. | `skills/advanced-development-agents/` | P3.1 | Planned |
| P3.3 | Agent definitions | Define `executor-light`, `executor`, `explorer` and `reviewer-risk` in `agents/`, matching the roles already named in `AGENTS.md`. | `AGENTS.md` currently promises roles that do not exist. | Each agent file declares its tools and its read-only or write scope, and the `AGENTS.md` section links them. | `agents/`, `AGENTS.md` | P3.2 | Planned |
| P3.4 | `tools/` helpers | Decide which helpers the skills genuinely need. | An empty directory is honest; a speculative helper is not. | Each helper has a caller and a documented purpose; no speculative helper is added. | `tools/`, `docs/context.md` | P3.1 | Planned |
| P3.5 | `security-pentesting` | Build the domain with playbooks that carry explicit authorization and evidence under `tests/`. | Security work without an authorization contract is a rule violation. | The authorization contract and the evidence location are written before the first playbook exists. | `skills/security-pentesting/`, `tests/` | P1.4 | Planned |
| P3.6 | AI Governance sub-skills | Split the governance domain into the focused skills `policy-check`, `decision-ledger` and `remote-auth`. | The old roadmap named these three skills; they were declared but never built. | Each of the three exists as a skill file with valid frontmatter and a documented scope. | `skills/ai-governance/` | P1.1 | Planned |
| P3.8 | `design` | Build the design domain: the rules a design task opens on demand. | The core routes by activity, and design is one of the activities it must route. | Same criteria as P3.1. | `skills/design/` | P3.1 | Planned |
| P3.7 | Downstream impact review | Review every rule in the core now that the domains exist, and confirm the core still fits. | The core was condensed before the domains existed. | Written confirmation in `docs/changelog.md`. | `CORE_RULES.md`, `docs/changelog.md` | P3.1, P3.2, P3.5, P3.6 | Planned |
| P3.9 | Decide how the four agents load | Verify what Codex, Pi and Antigravity support for sub-agents, then fix the loading per harness: native agent files where they exist, instructions in the core elsewhere. Reconcile the role names of `P3.3` with the four roles of the contract (companion, searcher, executor, adversarial judge). | `AGENTS.md` and `P3.3` name roles that differ from the operator's design, and support in three harnesses is unverified. | Each harness has a documented, verified loading mode or a stated gap; `P3.3` and `AGENTS.md` name the same roles as the contract. | `docs/cli-contract.md`, `AGENTS.md`, `docs/roadmap.md` | P2.9 | Planned |
| P3.10 | The four agents | Write the companion (editable voice, adaptive Evolution section, no authority beyond what the operator authorized) and the three craft agents (read-only searcher, executor bound to an approved plan, adversarial judge that sees the diff and the criterion), each under about 150 words. | Only the agent that talks to the operator carries a voice; judgment must not change with it. | Each agent file declares its tools and scope; the voice of the companion never reaches the other three, code or documents; checked by a guard. | `agents/`, `AGENTS.md` | P3.9 | Planned |

**Exit criteria (not yet met)**: all five declared domains hold content with frontmatter, `agents/` holds the four named roles, and the core rules have been re-reviewed against them.

---

## Phase 4 - Hygiene and measurement

Goal: remove the remaining known deviations and close the open measurements.

| ID | Title | What | Why | Acceptance | Files | Depends on | State |
|---|---|---|---|---|---|---|---|
| P4.1 | Persona template in English | Translate the persona template into the canonical artifact language. **Done on 2026-12-07**: the template is in English, and so are the option keys and values of the `companion-voice` component, which now share one vocabulary (`direct_verbosity`, `humor`: `none`, `light`, `notable`, `confirm_before_editing_code`). The live persona of an existing operator is theirs and was not touched. | The policy says canonical artifacts are in English; the template is in Spanish. | No Spanish remains in the template except the operator-facing example values. | `persona/PERSONA.template.md` | - | Done |
| P4.2 | Decide the fate of `.atl/` | Either ignore it as a generated artifact or track a curated registry. Facts for the decision (2026-12-07): it is gentle-ai's skill registry, not Keel-core's; harnesses configured by gentle-ai read it, the Keel profile does not; it holds the machine's absolute paths, so tracking it in a public repository would publish them. | It is untracked and unignored, so it shows up in every `git status`, and one careless `git add` away from the public remote. | The decision is recorded and `git status` is clean on a fresh clone. | `.gitignore`, `docs/context.md` | - | Planned |
| P4.3 | Remove absolute machine paths | Replace absolute paths in tracked files with repository-relative or upstream-relative references. | A tracked file that only works on one machine is a broken contract. | No absolute machine path remains in any tracked file. | `skills/ai-governance/SKILL.md` | - | Done |
| P4.4 | Backfill the changelog | Add the missing changelog entries for the 2026-11-02 commits. **Done on 2026-12-07 for the commits of 2026-11-02** (the nine without an entry now have one, from `git show --stat`); the commits of other days were not audited for this step. | The changelog has 2 entries for the 12 commits of 2026-11-02, so 10 commits are invisible in the history. | Every commit in `git log` maps to a changelog entry. | `docs/changelog.md` | - | Done |
| P4.5 | Measure the token budget | Measure the real cost of the always-on set with `/cost` before and after loading the core. | The 3k ceiling is the project's core bet and the current token figure is a character-count estimate. | The measured token numbers replace the word-count estimates in `README.md` and `docs/context.md`. | `README.md`, `docs/context.md`, `CORE.md` | - | Planned |
| P4.6 | Glossary | Add a glossary to the context document for the Keel/keel ecosystem naming and the harness names. **Done on 2026-12-07**: `docs/context.md` has a Glossary (the ecosystem, the five harnesses, the installed system, tools and standards). Whether every term of every document is covered is not checked by a test; the terms were chosen by checking which ones the documents use. | Undefined proper nouns slow every reader. | Every term used in the docs is either in the glossary or a common English word. | `docs/context.md` | - | Done |
| P4.7 | Guard: semantic contradiction in documentation | Assert that no document in the always-on set claims the same fact as both working and broken. The live instance: `README.md` listed the same seven guards under "Works today" (line 49) and under "Does not work today" (line 52). | The seven guards are all syntactic: paths, frontmatter, domains, names, commands, hashes. None reads meaning, so a sentence that contradicts the sentence above it passes every guard in the suite. That is the same class of defect that left a superseded decision reading as current in another repository for a full session, with zero tests covering it. | Done — `README.md` corrected in `914a02c`; `tests/test_semantic_contradiction.py` ships non-vacuous and green (33 tests). It was verified against the real defect, not a fixture: the original line was reintroduced and the guard failed naming the five shared items, then the file was restored and the suite went green. It reads only tracked files plus one temporary file, so a fresh checkout is the same tree it measures. | `README.md`, `tests/test_semantic_contradiction.py` | P1.4 | Done |

**Exit criteria**: no deviation listed in `docs/context.md` Known Issues remains open, and the token budget is measured rather than estimated.

---

## Out of scope

- Rewriting the upstream `dev-governance-kit`. Keel-core consumes it; only the copy and its drift check are in scope (`P1.2`, `P1.3`).
- The `gentle-ai` kit's own roadmap. It is a separate repository.
- Harness plugins and marketplaces, until the installer contract (`P2.2`) says what Keel-core ships.
- Anything requiring production credentials or a live harness account.

---

## Skills by domain

Every skill the core has or plans. A skill marked `Implemented` exists on disk; a skill marked `Planned` does not yet, and will be delivered by the phase noted.

| Domain | Skill | State | Phase |
|---|---|---|---|
| AI Governance | `ai-governance` | Implemented | P1.1 |
| AI Governance | `policy-check` | Planned | P3.6 |
| AI Governance | `decision-ledger` | Planned | P3.6 |
| AI Governance | `remote-auth` | Planned | P3.6 |
| Best Practices | `dev-rules-core` | Planned | P3.1 |
| Best Practices | `odd-minimal` | Planned | P3.1 |
| Best Practices | `work-unit-commits` | Planned | P3.1 |
| Security | `sec-review-playbook` | Planned | P3.5 |
| Security | `pentest-web` | Planned | P3.5 |
| Security | `pentest-auth` | Planned | P3.5 |
| Security | `pentest-api` | Planned | P3.5 |
| Advanced Agents | `loop-runner` | Planned | P3.2 |
| Advanced Agents | `verifier` | Planned | P3.2 |

---

## Next immediate actions

Work that needs no decision from the operator:

1. **The bench with real harness CLIs.** All five are in (`tools/test-harnesses.sh`, 41 checks, no network at run time). What remains: the same bench in the CI (needs the operator's approval to change it), and other operating systems. A CLI that cannot be pointed at a fake endpoint keeps the file-level check, and the documentation says which.
2. **P2.16 - the rest of the Go installer.** `update` (after `P2.5`), release checksums, and a run on macOS and Windows. Context7 and Engram wait for the decision below, because both download or execute something.

Waiting for the operator:

3. **The ledger budget (`P2.15`).** Antigravity cuts the end of the ledger at about 24,000 bytes, and the ledger grows at its end. `doctor` warns; the decision is how the ledger is shortened (a compact always-on part and a full part on demand).
4. **Copies go stale.** Codex and Pi hold a copy of the hub, so what the agent writes to the live persona or ledger reaches them only after `keel install` runs again (measured in the bench). Decide whether that is acceptable and documented, or whether the installer or a hook refreshes it.
5. **P2.5 - Consumption mechanism**, and how a third-party component is trusted and verified (the delivery is generic on purpose, so a component the operator did not write needs only a manifest; whether it is accepted is the open question).
6. **Merge decision - the current branch → `main`.** A human decides whether to open a pull request. Until then, `main` still holds the old tree.
7. **P4.2 - `.atl/`**: ignore it or track a curated registry.
