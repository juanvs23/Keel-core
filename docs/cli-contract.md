# Keel-core CLI contract (DRAFT 6)

Status: draft for review. Command names, flags, exit codes and paths are proposals. The runtime is decided (Go, `P2.5`); the consumption mechanism for downstream repos is still open there.

## Purpose
One command installs, checks, updates and removes the Keel-core system in the harnesses an operator already uses. It is guided for a human and scriptable for an AI, over the same plan.

## Architecture: one entry point
The core is a single file, `~/.config/keel-core/keel-core.md`, in the operator's config directory, outside the repository. Each harness imports that file from its main rules file and nothing else. Every other piece connects to the core, never to the harness.

```
~/.config/keel-core/                         Windows: C:\Users\<user>\.config\keel-core\
  keel-core.md            the only file a harness imports
  persona/PERSONA.md      live: the agent writes it
  live/FEEDBACK-LEDGER.md live: the agent writes it
```

- **Source:** `CORE_RULES.md` in the repository. The installer generates `~/.config/keel-core/keel-core.md` from it and appends a short connections section that imports the complements by relative path (@persona/PERSONA.md and @live/FEEDBACK-LEDGER.md, written without backticks because they resolve in the installed directory, not in this repository). Relative paths resolve from the importing file, so they hold on every OS.
- **Adding a complement** is a manifest of a complement kind (`internal/install` lists the kinds). `keel install` regenerates the hub, so a line written into the hub by hand is replaced (the previous hub is kept, see "What is never lost"), and it changes the harness files that cannot follow an include inside an include (every harness but Claude Code).
- **One block or import per harness** instead of three: install, update and uninstall touch one thing per harness.

The same relative path on every OS, so the import line is the same everywhere: `@~/.config/keel-core/keel-core.md`. The README and the project documentation state this path and say plainly that how `~` and relative imports behave on Windows is not yet verified.

### How each harness reaches the core
Each harness keeps its own method; the installer adapts to it and never forces one.

| Harness | Mechanism | Status |
|---|---|---|
| Claude Code | `@import` of `~/.config/keel-core/keel-core.md` from the harness's own CLAUDE.md; imports are recursive up to four hops, this needs two | verified, official docs |
| OpenCode | Entries in the `instructions` list of the harness's opencode.json, which accepts `~/` paths: the hub and, because OpenCode loads the files its list names and follows no includes, each complement as an entry of its own | the list and the paths: official docs; no include expansion: observed in the real program (below) |
| Antigravity CLI | `@[label](path)` inside the rules file inlines the target and `~/` expands; the installer writes one link for the hub and one for each complement, because the `@` lines inside a linked file are not expanded | the link syntax: official docs; no nested expansion: observed in the real program (below) |
| Codex | No include syntax in the official AGENTS.md guide: flattened block | verified in the guide; absence of an include is read from its silence |
| Pi | Context files are read verbatim, with no import expansion: flattened block | verified in the installed Pi 1.6.0 source (its resource loader) |

A flattened block is refreshed on every `sync`, because it is a snapshot of `~/.config/keel-core/keel-core.md` and its complements.

### Size limits that shape the core
- Antigravity truncates a rule file over 24,000 bytes, counted after its includes are expanded, and demotes the largest rules to pointers when the active rules pass 20,000 tokens in total.
- Codex stops adding AGENTS.md content at 32 KiB in total by default (`project_doc_max_bytes`).
- The live ledger grows with every entry. The always-on set must stay well under these ceilings, or the ledger must be split into a compact always-on part and a full part read on demand. This is a design constraint, not a detail.

## Principles
1. The always-on set stays small: only what the operator selects is installed.
2. One entry point: the core owns its connections.
3. One plan, two interfaces: the interactive and the non-interactive flows run the same plan.
4. Read before write: every command that writes has a `--dry-run` that prints the plan and changes nothing.
5. Back up before write; remove only what this tool added; a second run changes nothing.
6. Never degrade in silence: a failed step is reported and the exit code says so.

## Commands (proposed)

| Command | Does | Writes |
|---|---|---|
| `install` | Builds a plan from the selection, shows it, applies it | yes |
| `doctor` | Checks the installation; pass, warn or fail with a remedy hint | no |
| `update` | Checks whether a newer version exists | no |
| `sync` | Rebuilds the copies of the hub that Codex and Pi hold, from the installed hub and the live files; needs no repository | yes |
| `restore` | Lists backups and restores one | yes |
| `uninstall` | Removes only what was recorded as added | yes |

## Components (selectable)

| Component | Default | Loaded | Reached through |
|---|---|---|---|
| `core` | yes | always | `~/.config/keel-core/keel-core.md`, the entry point |
| `persona` | yes | always | an import line in `~/.config/keel-core/keel-core.md` |
| `ledger` | yes | always | an import line in `~/.config/keel-core/keel-core.md` |
| `skills` | yes | on demand | each harness's skills directory; the core's gate routes to them |
| `engram` | no | MCP server | each harness's MCP config |
| `context7` | no | MCP server | each harness's MCP config |

Presets (proposed): `minimal` = core, persona, ledger; `standard` = minimal + skills; `full` = standard + engram + context7.

## Two interfaces over one plan
- **Operator:** interactive. Detects harnesses, asks which components, prints the plan, asks to confirm.
- **AI:** non-interactive. `--component`, `--harness` and `--yes` replace every question; `--json` prints the plan and the result as data. It never prompts, and without `--yes` it applies nothing.
- **Plan:** a list of steps, each with harness, component, action (`add`, `update`, `keep`, `remove`), target path and status.
- **Exit codes (proposed):** 0 done; 1 a step failed; 2 usage error; 3 plan not applied because confirmation is missing.

## doctor
Read-only by default. With `--fix` it repairs what the tool owns.

Checks: harness detected; each harness imports `~/.config/keel-core/keel-core.md` and nothing else of Keel-core; `~/.config/keel-core/keel-core.md` equals what the current source would generate; every file it imports exists; live files exist; flattened blocks equal their source; MCP servers registered; Engram reachable; backups present. 

`doctor --fix` shows the repair plan first and asks for confirmation (`--yes` for an AI), backs up every file before changing it and records what it did. It repairs only what Keel-core owns:

| Problem | Repair |
|---|---|
| `~/.config/keel-core/keel-core.md` missing or different from what the source generates | Regenerate it |
| A flattened block missing or stale | Regenerate it |
| The import line Keel-core added is gone | Add it back |
| A live file missing | Create it from the template; never overwrite an existing one |
| An MCP server Keel-core registered is gone | Register it again |

It never edits a line the operator wrote, and it never deletes a live file. When the cause is outside what the tool owns (a duplicate import written by hand, a missing harness CLI), it names the exact line or command and stops.

## Update path
`update` compares the installed version with the available one and reports. `sync` regenerates `~/.config/keel-core/keel-core.md` and the blocks; `doctor` flags any copy that differs from its source. How a new version is fetched and verified depends on `P2.5`.

## Memory model (proposal, inspired by OpenClaw's documented design; not tested here)
The core stays small and what grows lives around it, in tiers. Nothing moves from a lower tier to the curated core without passing a gate.

| Tier | Keel-core surface | Written by | Reaches the model |
|---|---|---|---|
| Instructions | `~/.config/keel-core/keel-core.md` | Human only | Always |
| Curated core | Persona directives and the compact ledger | Operator request, or a gated consolidation | At session start, within a budget |
| Episodic | Engram: the full entries with their incidents | The agent while working | Only when searched; never at start |
| Review | A consolidation report for the operator | The consolidation | Never; for human reading |

Rules (proposed):
1. **No hidden state.** Every tier that is the fallback stays a plain file the operator can read and edit; Engram is the searchable history, not the only copy of a rule.
2. **Directives replace in place.** A changed preference rewrites its directive, with date and status (`active` or `superseded`); it never appends a contradicting line. Dated history lives in the episodic tier.
3. **The write path is the security boundary.** Each curated entry records where it came from, in a field written by code and not parsed from the text. Content of unknown origin can be stored and searched, but cannot enter the curated core or be injected automatically.
4. **Budget with visible truncation.** The curated core has a size ceiling. When it is exceeded, the injected copy is truncated and the file on disk stays intact, and `doctor` reports raw size against injected size.
5. **Failures never block a reply.** If Engram or the consolidation is down, recall degrades; the session continues with the files.
6. **Fixed rules, model judgment inside them.** Thresholds, eligibility and lifecycle are deterministic code; the model is used only where language judgment is needed.

Consolidation with gates (a background pass that proposes promotions from the episodic tier to the curated core, with a review report) is deferred: it is a later step, not part of the first version.

Open: whether the ledger stays append-only or becomes replace-in-place for standing rules, with its history kept in the episodic tier. OpenClaw argues an append-only list of preferences makes models answer from stale values; this contradicts the ledger's current append-only rule and is the operator's decision.

## Agents (proposal)
Four roles. Only the one that talks to the operator has a voice; the other three are neutral and craft-only.

| Agent | Voice | Permissions |
|---|---|---|
| Companion (orchestrator) | Editable and adaptable | All, under the core rules |
| Searcher | None | Read-only |
| Executor | None | Write, only on an approved plan; stops and returns to the companion when the plan does not cover something |
| Adversarial judge | None | Read-only; sees the diff and the acceptance criterion, never the executor's reasoning |

Design rules:
1. **Voice and judgment are separate.** Voice (tone, humor, nickname, closeness) is editable and may change a lot. Judgment (rigor, pushback, core rules, evidence) does not change with the voice. Adapting to the operator changes how it is said, never what is concluded.
2. **Two learning layers.** What the operator writes in the base voice is always respected. What the agent infers from the operator's treatment goes to a dated, evidenced Evolution section the operator can delete: visible and reversible, never a silent drift.
3. **Voice stays in the companion.** The three craft agents, code and documents stay neutral (core rule 9).
4. **Proactive, not autonomous.** The companion may anticipate, suggest and warn; it never acts beyond what the operator authorized (core rule 8).
5. **Delegate by cost.** The companion works inline by default and delegates only when the context cost justifies it.
6. **Small files.** One file per agent, under ~150 words; shared behavior (no further delegation, output format) lives in the core.
7. **Model tier per role** (searcher cheap, executor mid, judge strongest), set per harness.

Loading per harness: native sub-agent files where the harness has them (Claude Code, OpenCode); elsewhere the roles are instructions in the core. Support in Codex, Pi and Antigravity is unverified.

Reference: gentle-ai keeps the persona only in its orchestrator, delegates inline by default, and runs two blind read-only judges plus a fix agent (about 5,700 words across its review agents). This design drops the second judge and the fix agent: a rejection goes back to the executor through the companion.

## Skeleton status (P2.16)
What exists, so this contract does not read as more than it is. Go module at the repository root; command name `keel` is provisional.
- `keel doctor`: reads the manifests in `components/` and checks that every source they name is a file under the root. Read-only. Exit 0 healthy, 1 a blocking finding, 2 usage. Each finding carries a typed remedy; today every remedy is `manual`, because no repair exists yet.
- `keel plan`: builds a plan without asking (`--component`, `--set ID.OPTION=VALUE`), validated against the manifests; required components are always included; nothing is guessed.
- `keel tui`: Bubble Tea v2 (the module charm.land/bubbletea/v2, not the v1 path). Pick components, set options, confirm; writes the same plan `keel plan` would build for the same choices (a test checks the equality). Exit 3 when the operator leaves without confirming; without a terminal it refuses and points at `keel plan`.
- Manifests in `components/`: strict JSON (unknown fields rejected), the id must equal the file name, sources must be clean relative paths. A bad manifest is reported by `doctor` and never hides the good ones.
- `keel restore (--list | latest | ID) [--state-dir DIR] [--dry-run] [--json]`: lists the backups, newest first, or puts one back. `--dry-run` says what would change and changes nothing. A restore first saves the current state and prints its ID, so it can be undone with `keel restore <that ID>`. Exit 0 done, 1 no such backup, a damaged one or a failed write, 2 usage. Incomplete backup directories are reported on stderr and never offered.
- `keel doctor` also checks the installation. When the record `<state>/installed` shows that the installer connected a harness it compares what an install would leave with what is there: `hub-missing` and `import-broken` block (every harness points at the hub); `hub-stale`, `entry-stale` (the copy of the hub in a block differs), `entry-missing` (a connection the installer made is gone) and `live-missing` warn. Whether or not there is a record, it reports `old-entry` (the three-entry model of the shell installer: its blocks and its pointer imports), `duplicate-entry` (a direct import of the repository's core) and `legacy-rules` (the full development rules always-on); they would load the same content twice, so their remedy is `manual`: the installer never removes them, the operator does. A harness file that cannot be read for the check, such as a begin marker with no end, is a blocking `installation-unreadable`. Remedies are typed: `command` (the text is a keel command, today `keel install`) or `manual`. Not checked: files over a harness size limit, because the limits have not been verified against each harness's documentation.
- `keel doctor --fix [--yes]`: shows the repair plan first and asks for confirmation (on a terminal; without one it refuses with exit 3 unless `--yes` is given, which is what a model or a script passes), then runs the repairs the findings name and checks again; the report lists what it ran (`applied`). A remedy of kind `command` runs only when it is on a fixed list, today `keel install` (idempotent, one backup operation, `keel restore latest` undoes it); a `manual` remedy is never run and its finding stays. A healthy installation is not touched and takes no backup. A repair that fails is undone and reported, and the findings are checked again anyway.
- `keel doctor --state-dir DIR` also reads the backup store: an incomplete directory (`backup-usable`) or a snapshot whose saved copy is missing or does not match its hash (`backup-verified`) is a warning with a manual remedy; it never changes the exit code and never creates the store.
- `keel harnesses [--json]`: lists the five harnesses with where each keeps its rules file and its MCP registration, and whether it was found (its CLI on `PATH`, or its configuration directory; `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `XDG_CONFIG_HOME` and `PI_CODING_AGENT_DIR` are honored). It ports the detection of `installer/install.sh`, read-only, always exit 0. On this machine both detect the same four harnesses.
- `internal/deliver`: the ways a harness is connected, in Go. Block: content between `<!-- governance-kit:ID:begin -->` and `<!-- governance-kit:ID:end -->` (the kit's own markers, output identical to the kit's engine, checked against golden files it produced); import and link: one line, once; JSON list: one entry in a list such as OpenCode's `instructions`, keeping key order and every other value (only whitespace is normalised), and refusing a file that is not strict JSON, which its owner edits by hand. Differences from the kit by decision: a begin marker with no end marker is an error and the file is not written (the kit appends a second block and leaves the broken one), and a symlinked target is written through so the link survives. Removal of a block or a line is checked against the shell installer's own removal (14 cases).
- `keel install [--component ID]... [--only H,...] [--dry-run] [--json] [--state-dir] [--live-dir]`: the one entry point of the architecture above. It generates the hub, `<config dir>/keel-core.md` (default `~/.config/keel-core/`, or `KEEL_LIVE_DIR`), from the core component's source plus a connections section with one relative `@` line per complement (`persona`, `ledger`; a new complement kind is one row in `internal/install`); it creates the live persona and ledger from their templates when missing, never overwriting them; and it connects each detected harness to the hub the way that harness can be connected: Claude Code an `@` import, Antigravity a link for the hub and one for each complement (it expands the link and not the `@` lines inside the linked file), OpenCode the hub and each complement as entries of the `instructions` list of its JSON config (it follows no includes, so the `@` lines of the hub would reach it as plain text), Codex and Pi a managed block (`governance-kit:keel-core`) holding a copy of the hub with the complements inlined, because they have no include syntax. Only Claude Code follows an include inside an included file, so it imports the hub and nothing else of Keel-core, and a complement added later changes the hub and not its file (a test checks it). The others do not: Codex and Pi hold a copy (a block), OpenCode lists the files and Antigravity links them, and `keel install` refreshes those. This was observed in the real programs, not read from their documentation (see the bench below). No harness points at the repository. All harness files change inside one backup operation: a failure undoes every harness, and `keel restore latest` undoes a finished run. The live files stay out of the backup, so a restore never deletes what the operator wrote. It also refuses to create a live persona or ledger from its template when the earlier install read one with content from somewhere else: the earlier model wrote a pointer under `<state>/copies/` whose first line names that file, and an empty template at the new location would replace it for every harness. The refusal names the file and the three ways out (point `KEEL_LIVE_DIR` or `--live-dir` at its directory; link the new path to it; or `--new-live`, which starts from the template and still never touches the file elsewhere). A dry run refuses too, so the operator learns it before the real run. A harness that is requested and not detected is an error (exit 1). Verified in an isolated home with the five harnesses: dry run leaves the tree unchanged, a second run changes nothing, `uninstall` returns the operator's files, `doctor` reports nothing.
- The shell installer, `installer/install.sh`, still installs the earlier model (three entries per harness). Running both on one machine leaves both: `doctor` reports the earlier entries as `old-entry`. The Go installer replaces it, and the shell one is not changed to the hub model.
- `keel uninstall` (same flags as install): removes the connections install recorded and only those: the record is `<state>/installed`, the file the shell installer keeps (one `<harness> kit keel-core` line per harness, with the shell's harness names), and the lines it does not own are left in place. An entry that was already there before the installer ran is never recorded, so uninstall keeps it and says `kept`. The hub, the live files and the earlier entries stay. One backup operation, `--dry-run`, and a failure undoes every harness and keeps the record. A begin marker with no end, or an OpenCode config that is not strict JSON, is an error and nothing is written. For OpenCode it removes every `instructions` entry under the config directory (the hub and its complements) and keeps the operator's own entries.
- Clean-machine bench: `tools/test-clean-env.sh` builds `tools/docker/Dockerfile` from the checkout (Debian slim, an ordinary user, no agent CLI and no Node, the repository installed read-only under `/opt/keel-core`, the binary built without CGO) and runs `tools/docker/scenario.sh` in it with no network. 52 checks over eight scenarios: a machine with no harness (install refuses with exit 1 and creates nothing); a skill directory that is the operator's, which is never touched; all five harnesses (dry run changes nothing, install, a second install changes nothing, `doctor`); uninstall and restore; a write that fails halfway (permissions) and is undone; an OpenCode config with comments, refused and untouched; the earlier model, reported and not removed; `CLAUDE_CONFIG_DIR` and `XDG_CONFIG_HOME` honoured. Two defects put into the installer on purpose (no undo, a dry run that writes) are each caught. It is not part of the canonical command, because it needs Docker, and it is not in the CI. That bench checks what the installer writes.
- Real harness bench (all five harnesses, 41 checks): `tools/test-harnesses.sh` builds `tools/docker/Dockerfile.harnesses` on top of the clean image, adds real harness CLIs one at a time (Node only to install them), and runs `tools/docker/scenario-harnesses.sh` with no network. Each CLI talks to a fake model endpoint (`tools/docker/mock.js`) that records the request, so no account is needed and what the harness sent is what it loaded. Done: OpenCode 2.4.5 (the core, the persona and the ledger all arrive; a control with only the hub listed shows the persona does not, which is why OpenCode lists each complement) and Claude Code 2.1.337 (pointed at the fake endpoint through `ANTHROPIC_BASE_URL` and `ANTHROPIC_AUTH_TOKEN`, the gateway variables of its documentation: the core, the persona through the include inside the hub, the ledger and the operator's own text all arrive; without an install the core does not). Codex 0.174.0 (a custom provider in its `config.toml` with `wire_api = "responses"`, the only protocol it still accepts, which the fake endpoint now speaks: the core, the persona and the ledger inlined in the block, and the operator's text arrive; and the limit of a copy is measured: a ledger line written after the install does not reach Codex until `keel install` refreshes the block). Pi 1.8.0 (a custom provider in `models.json` with `api: "openai-completions"`; the same results as Codex, including the staleness of the copy). Antigravity CLI 1.5.25 (installed with Google's own script, pinned by sha256 in the Dockerfile; Gemini API-key mode of its documentation, `GOOGLE_GEMINI_BASE_URL` pointing at the fake endpoint, which now speaks the Gemini streaming protocol: the core, the persona and the ledger arrive through one link each, and a control with only the hub linked shows the persona does not). All five harnesses are in. The installed skill's description reaches the model of every one, and the size limit of Antigravity is checked against the real cut and the doctor warning together.
- `keel sync [--only H,...] [--dry-run] [--json] [--state-dir] [--live-dir]`: refreshes the copy of the hub that a harness with no include syntax (Codex, Pi) holds. The copy has the persona and the ledger written into it, so what the agent writes to the live files reaches those two harnesses only when it is rebuilt; the others read the live files themselves. This lag was measured with the real CLIs (a ledger line written after an install did not reach Codex or Pi, and did after the refresh) and the operator accepted it on 2026-12-07, with `keel sync` as the refresh. It works from the installed hub and the live files and takes no `--root`, because the installed system must not depend on the clone. It adds no connection (a harness without a copy is `skipped`; `keel install` connects it), writes all the copies in one backup operation that `keel restore` undoes, and a failure undoes them all and says `not-applied` instead of `updated`. The copy is built by the same function as `install`'s, and a test checks that each recognises the other's as current. It does not regenerate the hub from the core: that is `install`'s job, since the source of the core is the repository.
- Skills: a component of kind `skill` is a directory with a `SKILL.md` (the directory of its first source). `keel install` copies the whole directory to where each harness reads user skills, once per directory: Claude Code `<its config dir>/skills`, and `~/.agents/skills` for Codex, OpenCode, Pi and Antigravity. Those directories were measured with the real CLIs, not read from documentation (see the changelog of 2026-12-07). The copy carries the shell installer's ownership mark (the hash of the tree, nothing else: no path of the repository) and its record line, so each installer can update and remove what the other put there. A directory without the mark is the operator's: it is reported `respected` and never touched, and uninstall never removes it, whatever the record says. An update writes next to the destination and renames, so a failed copy leaves the old one; a link inside a skill is refused. Skills are directories, not files of the backup, so `keel restore` does not bring them back; `keel doctor` reports a copy that is gone (`skill-missing`) or that drifted (`skill-stale`), and `keel doctor --fix` runs `keel install`.
- Size limits: `keel doctor` warns (`size-limit`) when a harness that cuts its rules would cut what it is given, or is at 85% of it. Only where a cut was measured with the real CLI: Antigravity, at about 24,000 bytes counted after its links are expanded (the rules file plus every file it links). Claude Code, Codex, OpenCode and Pi cut nothing up to 154 KB of ledger (Codex's documented 32 KiB limit is for project files and did not apply to its global one). The ledger grows at its end, so the newest entries are what a cut loses. The remedy is manual, because how to shorten the ledger is a decision (`P2.15`).
- Not implemented: Context7 and Engram (the shell installer still does them), `update`, an automatic `sync` (a file watcher or a hook: only if the lag proves to matter), the configuration of the voice reaching the live persona file, release checksums. The shell installer is still the only one that changes a harness.
- `internal/backup`: tested, wired to `keel restore`, and used by `keel install`, `keel uninstall` and `keel doctor --fix`. It snapshots files into a central store under the state directory (`backups/<id>/`, files only, symlinks followed), restores last file first after verifying hashes and snapshotting the current state, and undoes a failed operation (`Apply`). `keel doctor` checks the backups (below). The central store replaces the sibling `.keel-bak-<stamp>` copies of the shell installer, because `restore --list | latest | <id>` needs the copies of one operation grouped; this is a proposal for the operator to confirm.
- Tests: `go test ./...`, which `tools/run-guards.sh` runs before the Python guards; the CI installs Go from `go.mod` and runs that script.

## What is never lost
The operator's persona, ledger and agents are theirs, and no update may cost them. What the installer writes falls in four classes, with a rule each:

| Class | Examples | Rule |
|---|---|---|
| The operator's live files | the persona, the feedback ledger | Never written when they exist: every command that writes was run over files with content and an old modification time, and neither the bytes nor the time changed (a test, and a check in the clean-machine bench). Created from a template only when missing, and only if nothing is at the path at the moment of the write (the file is linked into place, so one that appeared a moment earlier is never replaced). Refused when the earlier install read a live file with content elsewhere. Never in a backup, so a restore cannot delete what was written into them, and never removed by uninstall |
| Generated | the hub, the copies in Codex and Pi | Replaced by every install and sync. They hold no data of the operator's: a line written into the hub by hand is replaced, and the previous hub is kept (below) |
| Ours, marked | skills (agent files will follow the same rule) | Replaced only where the ownership mark says the installer put it there and the record agrees. A directory without the mark is the operator's and is reported `respected`, never touched, never removed |
| The operator's own | the rest of every harness file, every other skill, every other agent | Outside the managed block or line the installer owns: never touched (checked byte for byte) |

**A copy before every write.** Before an operation that writes anything (install, sync, uninstall, and so doctor --fix), the live files and the hub are copied to `<state>/live-history/<time>/` when they differ from the newest copy: private (700 and 600), at most 30 kept, one new copy only when something changed. A dry run keeps nothing. If the copy cannot be made, the operation stops before it writes anything. Nothing reads these copies back by itself: a recovery is the operator copying a file, so a copy can never be what overwrites newer work.

**Rules for what is not written yet.** `update` (`P2.14`) never writes a live file. When a new template adds a setting, `doctor` will report the difference, and applying it will be an explicit command that appends what is missing and never rewrites what is there, after the copy above. Agent files (`P3.3`, `P3.10`) carry the ownership mark and are recorded like skills, and an agent file of the operator's with the same name is respected. Each of these must come with a test that runs it over live files and agents with content and checks them byte for byte, as the existing one does for every command.

**What this does not protect**, said plainly: the copies are on the same disk as the originals (they guard against a bad write, not a lost disk), and deleting the state directory deletes them; the agent itself can write something wrong into the ledger, and the copy is what lets that be undone; and text typed inside a managed block, or on the line the installer owns, is replaced.

## Rollback
Backups before every write (exists today; the snapshot ids sort by time to the nanosecond and never go backwards, so `latest` is the newest even for two snapshots taken at the same instant). `restore --list | latest | <id>`. A failed install undoes the steps that succeeded, in reverse order. Documented limits: no locking, so an edit made during a run can be overwritten; a restore as a whole is not atomic.

## Migration from the current installer
The migration is assisted, not done by the installer. `keel doctor` reports (`old-entry`) when a harness file still has the three separate entries (the core, the persona pointer, the ledger pointer) of the shell installer: they are the operator's lines. While they stay beside the new import, the same content reaches the model twice: the old core import and `~/.config/keel-core/keel-core.md` carry the same text from two different files, and the persona and the ledger arrive once through the old pointers and once through `~/.config/keel-core/keel-core.md`. That doubles the always-on tokens and repeats every rule.

The model removes the old, redundant entries, with the operator's confirmation, and then runs `doctor` to confirm that each harness imports `~/.config/keel-core/keel-core.md` and nothing else of Keel-core. `doctor` names the lines; it does not remove them.

## Out of scope
Downstream consumption (`P2.6`).

## Open decisions
- Decided by the operator on 2026-12-06 (`P2.5`): the installer is a Go binary, the TUI uses Bubble Tea, releases are one binary per platform with checksums. Decided on 2026-12-07: the installer delivers the rules itself and Node is not required. Delivery is generic: one way of connecting per harness and one kind per component, so a new complement, even one Keel-core did not write, needs only a manifest. Decided on 2026-12-07: a downstream repository is a fork of this one (`xms-keel` and `coltman-keel`, identical to the core for now); the copies that Codex and Pi hold may lag behind the live files, and `keel sync` is the refresh. Open: how a third-party component is trusted and verified (the operator will decide it after analysing their own system).
- Name of the command.
- Where the installation state is recorded.
- Whether `~` and relative imports behave on Windows as on Linux; until verified, the documentation says so.
- How the ledger stays under the size limits as it grows.
- Whether the live files keep their current location when `KEEL_LIVE_DIR` points elsewhere.
- Agent loading in harnesses without native sub-agents (Codex, Pi, Antigravity): verify before committing to a format.
- Whether the companion's Evolution section lives in the persona file or in the ledger.
