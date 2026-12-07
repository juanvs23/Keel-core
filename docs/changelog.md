# Changelog

## 2026-12-07 - `keel install` will not replace the operator's live files with empty templates
- Prompted by the operator ("the ledger and persona I use must have content"): the analysis of their machine had shown that a default install would create template persona and ledger in `~/.config/keel-core/` while their real ones, with entries, live in another directory, and every harness would have received the empty ones. Their files were checked (persona: 8 evolution entries; ledger: 12 entries; identical to what the session had loaded; a byte-identical backup was taken first, with hashes). The earlier model left pointers under `<state>/copies/` that name the live file it read, so the installer can tell. It now refuses, in a dry run too, naming that file and the ways out (`KEEL_LIVE_DIR` or `--live-dir`, a link, or `--new-live`). On the operator's real machine, a dry run with the default directory now refuses, and with `KEEL_LIVE_DIR` set to their directory it reports their persona and ledger as present. Nothing of theirs was written
- 7 unit tests, 1 CLI test and 8 checks in a new scenario of the clean-machine bench (60 in all): refusal of the persona and of the ledger, the dry run, the live directory pointed at the file, a linked directory, `--new-live` (and the file elsewhere is never touched, not even then), and the cases that must not refuse (the pointed file is gone, empty, is the same file, or the pointer file is not a pointer). Mutations: never refusing, ignoring `--new-live` and refusing over an empty file are detected; two conditions are defensive and equivalent (the same-path check, which an existing file never reaches, and the parse of a non-pointer, which yields an empty path anyway)

## 2026-12-07 - Two defects found by running `keel doctor` on the operator's real machine
- `keel doctor` did not report that a harness file imported `CORE_RULES.md` straight from the clone (a `duplicate-entry`), on the one machine where it mattered. Two causes, both invisible to tests with absolute temporary paths: the default `--root .` is relative and a relative path never equals the absolute one an import line names (the root is now made absolute wherever it becomes install options); and a relative `@path` in a harness file was compared against the directory the program ran from, when a harness reads it relative to the file that holds the line (it now resolves against that file's directory). Tests: a doctor run with the root written three ways, and a relative import checked from a different working directory; the mutation that restores either behaviour fails a test
- Read-only analysis of the operator's system (no file of theirs was written): the report is in the conversation, not in this repository, because it names private paths and the repository is public

## 2026-12-07 - `keel sync`, and two decisions of the operator
- **Decision, copies:** the operator accepted that the copies of the hub in Codex and Pi lag behind the live files, with `keel sync` as the refresh and the lag documented. **Decision, downstream:** `xms-keel` and `coltman-keel` are forks of the core, identical to it for now; `xms-keel` is a project for another company, `coltman-keel` the more advanced version, probably for sale; both must keep the basics and the way the core works. So there is no package or submodule to design (`P2.5`): a fork inherits the guards and the benches, and what remains open is what a fork may change and how it takes updates. The README, CORE.md, docs/context.md and the roadmap said "stable track" and "recent-features track", which was the previous assumption, and now say what the operator decided. The same pass corrected the branch those documents named as the current work (it was `feat/docs-truth-pass`; it is `feat/go-installer-skeleton`, and the `main` on GitHub is an ancestor of it)
- **`keel sync`:** rebuilds the copies that Codex and Pi hold, from the installed hub and the live files, with no `--root`: the installed system must not depend on the clone. It adds no connection, writes everything in one backup operation (undone together on a failure), and its copy is built by the same function as `install`'s, with a test that each recognises the other's as current. 7 mutations were run: 6 are detected, and the seventh (`o.DryRun` in a condition that a dry run never reaches) is equivalent, not a hole
- Defects found by the tests, both mine: when a damaged file failed during the inspection, the report still said the other harness was `updated` although nothing had been written, because a planned state was reported as a fact; planned states are now settled to `updated` only after the write and to `not-applied` after a failure. And no test covered a failure during the write after another write had succeeded (read-only directory, skipped as root); it does now, and the mutation that reports `updated` after a failure is detected
- The two benches use `keel sync` with no `--root` for the refresh of Codex and Pi (53 checks on the clean machine, 41 with the real harnesses)

## 2026-12-07 - Skills in Go, measured size limits, persona template in English, glossary
- **Skills (`P2.16`):** `keel install` writes each skill component to the directory its harnesses read. The directories were measured, not read from documentation: a skill with a unique mark was put in every candidate directory and the marks that reached the model of each real CLI were counted. Claude Code reads only `~/.claude/skills`; Codex, OpenCode, Pi and Antigravity all read `~/.agents/skills` (OpenCode also `~/.claude/skills`; Antigravity also three `~/.gemini` directories). Two directories cover the five, so a skill is written twice, not five times, and `~/.gemini/config/skills`, which the shell installer used for Antigravity, is not needed. The directory of Claude Code follows `CLAUDE_CONFIG_DIR`
- A skill copy carries the shell installer's mark file and hash (ported and checked against its helper on a tree with a subdirectory, a non-ASCII file and a mark), and its record line, so each installer can update and remove the other's. A directory without the mark is the operator's and is never touched; with the mark it is replaced when the source changes, by writing next to it and renaming, so a failed copy leaves the old one. A link inside a skill is refused. The mark holds the hash and not the repository path, which the shell also wrote: the clean-machine bench found it (a file under a harness directory naming the clone), and the path is gone
- **Size limits (`P2.10`):** a ledger of 10 to 154 KB, numbered line by line, was sent through every real CLI and the highest line that reached the model was counted. Claude Code, Codex, OpenCode and Pi cut nothing up to 154 KB (Codex's documented 32 KiB limit is for project files and did not apply to its global file). Antigravity cuts at about 24,000 bytes, as its documentation says, counted after its links are expanded: with a 30 KB ledger only 19,520 bytes of it arrive. The ledger grows at its end, so the newest entries are what is lost. `keel doctor` now warns (`size-limit`) at 85% and above for a harness whose cut was measured, adding up the rules file and every file it links; the remedy is manual, because how to shorten the ledger is a decision (`P2.15`). The bench checks the real cut and the warning together
- **Skills in the bench:** the description of the installed skill reaches the model of all five real CLIs. 52 checks on the clean machine and 41 with the real harnesses. 15 valid mutations of the new code were run (others did not compile and were redone); 2 survived the first tests and each exposed a hole in a test: a copy recorded but without the mark (uninstall must keep it), and the check that a failed update leaves the old copy, which looked at the second directory when the failure happens in the first. Both are now covered and detected
- **`P4.1`:** `persona/PERSONA.template.md` is in English, and the option keys and values of `companion-voice` use the same vocabulary. **`P4.6`:** `docs/context.md` has a glossary
- Two statements in `docs/context.md` were false and are corrected: the pinned `dev-governance-kit` commit is published (checked against the remote), and the changelog no longer lacks the 2026-11-02 commits. The entry about `.atl/` now says what it is (gentle-ai's registry, with absolute paths of this machine, read only by harnesses that gentle-ai configured)

## 2026-12-07 - The harness bench no longer eats the disk
- Found by looking at the disk: `/` went from 84% to 90% used during this session, and 24.6 GB of that was Docker build cache created by the bench. The cause was the layer order of `tools/docker/Dockerfile.harnesses`: the scenario and the fake endpoint were copied before the five `npm install` layers, so every edit to the scenario reinstalled five CLIs (about 6 GB each time). Now the installs come first and what changes often comes last. After the change, editing the scenario and rebuilding takes 0 seconds and no disk, and the four `npm install` layers show as cached
- The reorder broke the build once, and the build said so: `COPY --chmod=0644` also applies the mode to the directory it creates, so `/opt/mock` could not be entered and the warm-up of OpenCode could not start the fake endpoint. The warm-up fails the build when OpenCode never reaches the endpoint, which is why the image was not built half broken. The mode is now 0755
- Clean-up, done with the operator's go-ahead: the build cache records created that day (109, all from Keel-core; checked by their descriptions before pruning by id, so the cache of other projects was not touched) freed about 17.5 GB; the operator also had `uv cache clean` run, 58 GB. `/` ended at 72% used. `uv cache prune` has no dry-run in uv 0.12.5, contrary to what I first proposed without checking

## 2026-12-07 - Antigravity CLI in the bench, and the same defect as OpenCode
- The real Antigravity CLI 1.5.25, installed with Google's script (`curl -fsSL https://antigravity.google/cli/install.sh | bash` in its README). The script was downloaded and read first: it asks a Google server for a manifest, downloads the binary and checks its sha512 against that manifest (integrity of the transfer; the manifest comes from the same origin), copies it to `~/.local/bin` and runs `agy install`, which appends to `.bashrc` and `.profile`. The Dockerfile pins the script by sha256, so a changed script fails the build until someone reads it. The script rejects `--skip-aliases` and `--skip-path`, which the documentation lists
- Run against the fake endpoint in Gemini API-key mode (the documented `modelProvider` setting, `GEMINI_API_KEY` and `GOOGLE_GEMINI_BASE_URL`), which now speaks `:streamGenerateContent?alt=sse`. First result: the core arrived and the persona and the ledger did not. Antigravity expands the `@[label](path)` link but not the `@` lines inside the linked file, the same defect OpenCode had, and the specification's "verified" mark covered only the link syntax. The installer now writes one link for the hub and one for each complement. With that, all three arrive; a control with only the hub linked reproduces the defect
- Consequence: only Claude Code follows nested includes. Four of the five harnesses need the complements delivered by the installer one way or another (a copy in a block for Codex and Pi, a list entry for OpenCode, a link for Antigravity), so a complement added later changes four harness files and the hub, not one. The documentation said otherwise and has been corrected
- Uninstall removes every link to a file under the config directory and keeps the operator's own text. 3 of 3 mutations of the new code are detected, and the base bench (43) and the harness bench (32) pass
- All five real harnesses are now in the bench

## 2026-12-07 - Pi in the bench
- The real Pi 1.8.0 (npm `@earendil-works/pi-coding-agent`, installed with `--ignore-scripts` as its README says; Node 22.19 or newer) runs `pi -p` against the fake endpoint through a `models.json` provider with `api: "openai-completions"`. Core, persona and ledger (inlined in the block) and the operator's AGENTS.md text arrive; the staleness of the copy is the same as Codex's. 25 checks in the harness bench. The version the specification mentions (1.6.0) is older than this one; the bench pins nothing and says the version it ran

## 2026-12-07 - Codex in the bench
- The real Codex 0.174.0 (npm `@openai/codex`) runs `codex exec` against the fake endpoint, which now speaks the OpenAI Responses protocol (`/v1/responses`); Codex's own source says `wire_api = "chat"` was removed and only `responses` is accepted. Core, persona and ledger (inlined in the block) and the operator's AGENTS.md text all arrive. 18 checks in the harness bench
- Measured, not assumed: a copy goes stale. A ledger line written after the install does not reach Codex, and it does after `keel install` runs again. The agent writes the live files, so Codex and Pi (which hold copies) lag behind Claude Code, Antigravity and OpenCode until a refresh; the contract names this (`sync`), and today `keel install` is the refresh. Whether to refresh automatically, or document the lag, is a product decision not taken here

## 2026-12-07 - Claude Code in the bench
- The real Claude Code 2.1.337 (npm `@anthropic-ai/claude-code`, as its documentation says) runs `claude -p` against the fake endpoint, which now also speaks the Anthropic Messages API (`/v1/messages`, streaming and not). No account; the bench runs with no network. The request carries the core, the persona (through the `@` line inside the hub: nested includes are followed, as the specification said), the ledger and the operator's own CLAUDE.md text. Run without an install, the same command shows no core and still the operator's text, so the check can fail
- No defect found in the installer by this step; 11 checks now in the harness bench

## 2026-12-07 - OpenCode does not follow includes: found by running the real program
- Method: the real OpenCode 2.4.5 (installed from npm, `@opencode/cli`, the package its current documentation names) in a throwaway container, with a fake model endpoint that records every request it receives, so no account is needed. `opencode debug paths` confirmed its config directory is the one the installer uses, and `opencode debug config` showed it reads the `instructions` entry the installer writes
- Finding: the request carried the core (the hub is loaded) and the literal text `@persona/PERSONA.md`, but not the persona. OpenCode loads the files its `instructions` list names and does not expand the `@` lines inside them, so with a single entry the persona and the ledger never reached OpenCode. The documentation does not say that includes are followed, and the file-level tests could not see it
- Fix: the OpenCode config now lists the hub and each complement as entries. Consequence, said plainly: adding a complement changes OpenCode's config (it does not change the files of Claude Code or Antigravity, which follow includes); the live files are still read each session, so they stay fresh. Uninstall removes every entry under the config directory and keeps the operator's own. The test that said a complement changes no harness file was wrong for OpenCode and now says which harnesses it holds for. 4 of 4 mutations of the new code are detected
- Re-run against the real OpenCode after the fix, in the bench (`tools/test-harnesses.sh`, no network): the core, the persona and the ledger all arrive, and a control with only the hub listed reproduces the defect (the persona does not arrive). The bench image warms OpenCode's provider package at build time and fails the build if the warm-up never reaches the endpoint. A first build failed because `RUN` uses `sh`, which has no job control; the warm-up moved to a script
- Claude Code, Codex, Pi and Antigravity are not yet checked against the real programs

## 2026-12-07 - A clean-machine bench in Docker
- `tools/test-clean-env.sh`, `tools/docker/Dockerfile`, `tools/docker/scenario.sh`, `.dockerignore`: Debian slim with an ordinary user, no agent CLI and no Node; the binary is built without CGO in a Go image; the repository goes in read-only at `/opt/keel-core`; the scenario runs with `--network none`. 43 checks in seven scenarios (see docs/cli-contract.md). About 30 seconds once the base images are pulled
- The first run had 3 failures, all in the script and none in the installer: its helper added `--root` to `harnesses` and `restore`, which do not take it
- Two defects put into the installer on purpose are caught: no undo on a failed install (3 checks fail) and a dry run that writes (2 fail). The installer was restored and its Go tests pass
- Limits, said plainly: it checks what the installer writes and not that a real harness reads it, because no harness CLI is in the image yet; it is not in the canonical command or in the CI (it needs Docker, and changing the CI needs the operator's approval); it runs only Debian on amd64

## 2026-12-07 - The central hub: one entry point for every harness (P2.9)
- The operator corrected the direction: Keel-core is a central system, one for all harnesses. I had built `keel install` as a port of the shell installer's model (three entries per harness, pointer files, installed copies), which is the model `P2.9` was written to replace; I did it for compatibility and left `P2.9` for later, and that was the wrong call. The design was already in docs/cli-contract.md ("one entry point"); this work implements it
- `keel install` now generates the hub, `<config dir>/keel-core.md`, from the core plus one relative line per complement (persona, ledger), creates the live files from their templates when missing, and connects every detected harness to the hub the way it can be: Claude Code an `@` import, Antigravity an `@[keel-core](path)` line, OpenCode an entry in `instructions` (verified in OpenCode's current documentation: the list accepts `~/` paths and the entries of every config document are combined), Codex and Pi a managed block with a copy, since they have no include syntax. This replaces the entries of the previous changelog item ("`keel install` for the always-on set"), the copies directory and the pointer files; that entry and the next two describe the earlier model and are kept as history
- New in internal/deliver: `AddToList`, `RemoveFromList` and `HasInList` (an order-preserving edit of a JSON list, strict JSON only: a config with comments is refused and left untouched), `RemoveLine`, `Tilde`. internal/harness: a connection `Strategy` per harness (`import`, `link`, `json`, `block`) and the JSON `Config` of OpenCode
- Property tested: adding a complement changes the hub and no harness file that imports it; only the Codex and Pi copies are refreshed. No harness file names the repository
- Defect found by the tests: a harness that already imported the hub under another spelling of the same path (absolute instead of `~/`) was not recognised and got a second line. The import is now recognised by what it points at
- Defect found by the tests: `doctor` read the real machine in a test that had to be hermetic, because it now reports the earlier model whether or not there is a record. `run()` takes the machine from a variable that the tests replace with an empty one
- `doctor`: `hub-missing`, `hub-stale`, `entry-missing`, `entry-stale`, `live-missing`, and `old-entry` for the earlier three-entry model (blocks `keel-core-rules`, `keel-persona-copy`, `keel-ledger-copy` and imports of the old copies), reported even without a record and never removed by the installer. 9 of 9 mutations are detected
- Verified in an isolated home with the five harnesses (no real machine): the dry run leaves the tree unchanged to the byte and the timestamp, the install is idempotent, `uninstall` returns the operator's files, `restore latest` brings the install back, `doctor` reports no findings. The Codex block is 8.9 KB; its documented ceiling is 32 KiB, and it grows with the ledger
- Not done: the same checks in a container (planned, in an isolated environment with Docker), several Claude Code profiles, skills, Context7, Engram, `update`. The shell installer still installs the earlier model; both on one machine leave both, and `doctor` says so

## 2026-12-07 - `keel doctor --fix` (P2.11)
- `keel doctor --fix [--yes]` shows the repair plan on stderr and asks first (the contract says so; my first version ran at once, which I corrected before committing): on a terminal it prompts, without one it exits 3 unless `--yes` is passed. It runs the `command` remedies of the findings, only those on a fixed list (today `keel install`), then checks again and reports what it ran. A healthy installation is untouched and takes no backup; a `manual` remedy is never run; a failed repair is undone and reported. Tests: repair of a deleted copy and of a hand-edited one with exactly one backup, nothing done when healthy, a duplicate entry (manual) left alone, and the list of repairable commands tested directly (`rm -rf ~` and `keel uninstall` are refused)
- Two layers guard the same thing (the remedy must be a `command`, and it must be on the list), so removing either one alone is not detected by an end-to-end test; the list was extracted to `repairable` and tested directly, because it protects a case that cannot occur today
- Not done: `doctor --fix` cannot yet repair a damaged backup or a manifest (they have `manual` remedies on purpose), skills, Context7, Engram, `update`

## 2026-12-07 - `keel doctor` checks the installation (P2.10, partial)
- internal/doctor `Installation`: compares what an install would leave with what is on disk. Blocking: `copy-missing`, `import-broken`, `installation-unreadable`. Warning: `copy-stale`, `entry-stale`, `entry-missing`, `live-missing`, `duplicate-entry`, `legacy-rules` (the last two port the notes of the shell installer). It looks only when the record shows an install, and it writes nothing (a test compares every file before and after). Remedies are typed: `command` (`keel install`) or `manual`
- To avoid two copies of the logic, `install.Run` was split into "work out what is wanted" and "write it"; `doctor` reuses the first. No test changed
- On a home installed by the shell installer, `keel doctor` reports no findings
- 7 of 7 mutations are detected, after three gaps in my first tests were closed: a stale or missing entry was masked because two harnesses shared one check name, the legacy block form was untested, and the "no record" test would have passed without its gate
- Not done: the size limit of a harness file (limits unverified), `doctor --fix` (the `command` remedies are what it will run), skills, Context7, Engram, `update`

## 2026-12-07 - `keel uninstall`, and a defect in the backup ids
- `keel uninstall`: removes what install recorded, sharing the shell installer's record file and harness names, so each can remove what the other installed. internal/deliver gained `RemoveBlock` and `RemoveImport`, checked against the shell's own removal on 14 cases (golden files from its helper). `kept` for anything the installer did not add. One backup operation, dry run, failure undoes everything
- Verified across both installers on one HOME: shell install then shell uninstall as the reference; shell install then Go uninstall, Go install then shell uninstall, and Go then Go give the same harness files, copies and live files. The only difference is the record, where Go keeps the shell's skill and Engram lines because it does not own them
- Defect found by the new tests, in my own `internal/backup`: the snapshot id had second resolution plus two random bytes, so two snapshots in the same second sorted at random and `latest` could return the older one. My backup tests had hidden it with a fake clock that moves a second per call. Fixed: the id carries nanoseconds and is moved past the newest id that exists, so it never goes backwards; a test with a clock that does not move takes 30 snapshots and checks `latest` and the list order each time, and fails against the old code
- Mutations of the removal found two gaps in my first cases (a remainder of blanks after removing an import, an import that reaches its source through a link); both now have a case. 5 of 5 mutations are detected
- Not done: skills, Context7, Engram, the legacy notes, `update`

## 2026-12-07 - `keel install` for the always-on set (P2.16, partial)
- internal/install, `keel install`, components/feedback-ledger.json: core rules, persona and ledger to the detected harnesses, in one backup operation (a failure undoes every harness; `keel restore latest` undoes a finished run). Delivery by kind: a component of a known kind needs only a manifest
- Verified against the shell installer: both run on the same HOME with the same starting files, 11 files compared, identical byte for byte, and each recognises the other's result. The first comparison failed for two reasons that were mine and not the installer's: I had used two different HOME paths (the files embed the path), and the Go order followed manifest names (persona before core) while the kit delivers core, persona, ledger; the order is now by kind
- Design point: the persona and the ledger are kept out of the backup on purpose. A restore removes files that did not exist when the snapshot was taken, so including a live file created by the install would let a restore delete what the operator wrote into it afterwards. A test covers it
- 10 tests in internal/install and 2 in cmd/keel; 7 mutations (order, no backup operation, live file overwritten, core read from the repository, and the three ways a dry run could write) each fail a test
- Not done: skills, Context7, Engram, the legacy notes, `uninstall` and its record, `update`. The shell installer remains the one that does those; `P2.16` stays Planned and `P2.12` too until the Go installer replaces it

## 2026-12-07 - The Go installer delivers the rules itself (P2.5, partial)
- Decision by the operator: Node is not required; the installer delivers the rules. It must stay open to components Keel-core does not write, so delivery is data (a strategy per harness, an ID per component), not code per component. Trust and verification of third-party components is deferred by the operator. Recorded in docs/roadmap.md (`P2.5`) and docs/cli-contract.md
- internal/deliver: the kit's block and import strategies in Go. 13 golden cases (12 compared byte for byte, the 13th is the unclosed block) generated by running the kit's own engine (commit 58deb64) on the same inputs; the Go output is identical byte for byte, including the `changed` flag. 7 mutations (no trim, separators, padded-line match, legacy migration, always write, unclosed block ignored, protected file) each fail a test; two first mutations only failed to compile and were redone
- Found in the kit: with a begin marker and no end marker its engine appends a second block and leaves the broken one in the file. Go refuses and writes nothing. This is a deliberate difference, and it is not reported upstream yet
- Not done: removal (uninstall), wiring to `install` (which does not exist), reading the delivery table (strategy and file per harness) from data. The kit stays the pinned dependency of the shell installer until the Go `install` replaces it

## 2026-12-07 - Harness detection in Go
- internal/harness: a port of the detection in `installer/install.sh` (CLI on `PATH` or configuration directory; the same environment overrides and the same rules and MCP files per harness), with the environment injected so tests never read the machine. `keel harnesses [--json]` prints it
- Checked against the shell installer on this machine: both find claude, codex (directory only), opencode and pi, and not antigravity. 6 tests, one of which fails if a harness known to the manifests is missing from the detection
- Not done: `doctor` does not use it yet (a doctor check that needs a harness would fail on a machine with none, so it waits for `install`); `install`, `update`, `doctor --fix`. The Windows and macOS paths are the shell installer's, not verified there

## 2026-12-07 - `keel doctor` checks the backups (P2.10, partial)
- internal/doctor: `Backups(stateDir)` reports an incomplete backup directory (`backup-usable`) and a snapshot whose saved copy is missing or altered (`backup-verified`), as warnings with a manual remedy; a store that does not exist is not a finding and doctor never creates it. cmd/keel: `keel doctor --state-dir`; the existing doctor tests now pass a temporary state directory, so they do not read the operator's real backups
- A mutation that skips the verification fails the tests. Not done from `P2.10`: missing or stale copies, broken imports, duplicate entries and size limits, which need harness detection

## 2026-12-07 - Backup package tested, and `keel restore` (P2.12)
- internal/backup/backup_test.go: 16 tests written against the contract: round trip with modes, a file the operation created is removed, a restore can be undone, a tampered or missing copy is refused before anything changes (and creates no snapshot), an incomplete directory is a problem and never a backup, order newest first, path traversal refused, symlinks keep their link, preview changes nothing, `Apply` undoes a failed operation and keeps the snapshot on success
- Mutations: no hash check, no removal of created files, no snapshot before a restore and no undo in `Apply` each fail a test. Two of my first mutations were invalid (one did not compile, one changed only the message) and were redone. The path-traversal guard has two independent layers (the id must equal its base name, and a snapshot must name itself), so removing one alone is not detected; that is defence in depth, not a gap
- cmd/keel/main.go: `keel restore (--list | latest | ID) [--state-dir] [--dry-run] [--json]`, exit 0/1/2; tests in cmd/keel/main_test.go cover list, latest, id, dry run, JSON, a missing or unknown backup, bad usage and a tampered backup
- Not done: no install calls `internal/backup` yet, so nothing creates backups through it; the doctor check of the backups; `doctor --fix`. `P2.12` stays Planned until a failed install is undone through `Apply`

## 2026-12-06 - Backup package started, and gentle-ai described as an inspiration (P2.12)
- internal/backup/backup.go: snapshot, list, verify, preview, restore and apply (undo a failed operation) over a central store. Written and vetted, **not tested** and not connected to a `keel restore` command; the work stopped there at the operator's request. docs/cli-contract.md says so
- docs/context.md: Keel-core is inspired by gentle-ai and is not part of it (it said it replaced it). AGENTS.md: the convention about `gentle-ai-*` skills is removed, since no such skill exists in this repository
- Next: tests for the backup package (round trip, a tampered copy is refused before anything changes, a restore can be undone, symlinks keep their link, a failed `Apply` leaves the files as they were), then `keel restore` and a doctor check of the backups

## 2026-12-06 - The canonical command and the CI run the Go tests
- tools/run-guards.sh: runs `go test ./... -count=1` before the Python guards; a missing Go fails the command with a message, it is never skipped. The CI change was approved by the operator (rule 8)
- .github/workflows/guards.yml: a step installs Go with `actions/setup-go@v7`, reading the version from go.mod, before the existing steps; nothing else in the workflow changed
- README.md: the Tests section says the script runs the Go tests first and lists Go among the requirements; docs/cli-contract.md no longer says the Go tests are outside the command
- Not verified here: the workflow has not run on GitHub yet; it runs on the first push

## 2026-12-06 - Skeleton of the Go installer (P2.16)
- cmd/keel/, internal/manifest, internal/doctor, internal/plan, internal/tui, components/, go.mod: `keel doctor`, `keel plan` and `keel tui` over three manifests (`core-rules`, `ai-governance`, `companion-voice`). Bubble Tea v2.2.0 (the module charm.land/bubbletea/v2), whose API differs from v1 (`View()` returns `tea.View`, keys are `KeyPressMsg`); checked in the module's own source, because the documentation index mixed both
- The TUI and `keel plan` give the same plan for the same choices, checked by a test and by driving the real binary through a pseudo-terminal. `doctor` against the repository is healthy; against a tree with the sources removed it exits 1 with a remedy per finding
- Defect found and fixed while testing: the first check for a terminal accepted `/dev/null`, because it is a character device; it now uses a real terminal check, and a test fails against the old check
- 26 Go tests (46 counting subtests). Six mutations of the code (directory accepted as a source, source check skipped, required components forgotten, a required component toggled off, unknown manifest fields accepted, the old terminal check) each fail a test. Two of the first mutations only failed to compile and were redone so that they measure the test
- Cross-compiled without CGO for linux, darwin and windows on amd64 and arm64 (4.1 to 4.5 MB each); only built, not run, on macOS and Windows
- Not done: `install`, `restore`, `update`, `doctor --fix`, harness detection, release checksums. `go test ./...` is not yet part of `tools/run-guards.sh` or the CI; changing the CI needs the operator's approval. docs/cli-contract.md has a "Skeleton status" section, docs/roadmap.md notes the skeleton in `P2.16`

## 2026-12-06 - The installer runtime is Go (P2.5)
- The operator decided that the installer is a Go binary with a Bubble Tea TUI, shipped as one release binary per platform. Measured on this machine, startup with the TUI loaded: Go 3 ms, Node with Clack 63 ms, Python with Textual 258 ms, Node with Ink 355 ms (a hello world, not a real application)
- docs/roadmap.md: `P2.5` restated (runtime decided, consumption mechanism and the Node requirement of the pinned kit still open); new step `P2.16` (packaged installer in Go); `P2.9` now depends on `P2.10` and `P2.16`, so the installer and the diagnostics come before the harness integration
- docs/cli-contract.md: status line and open decisions updated. The shell installer is still the only implementation; nothing in Go exists yet

## 2026-12-06 - The CLI contract is written down and its steps are on the roadmap
- docs/cli-contract.md: new, a draft. One entry point (`~/.config/keel-core/keel-core.md`) that every harness imports by its own mechanism, `doctor` with `--fix`, `restore`, components and presets, an update path, a memory model with tiers, and four agents (a companion with an editable voice, plus a searcher, an executor and an adversarial judge). Everything in it is a proposal; nothing in the installer implements it yet
- docs/roadmap.md: steps `P2.9` to `P2.15` (entry point, `doctor`, `doctor --fix`, `restore`, presets and guided flow, update path, ledger budget) and `P3.9`, `P3.10` (agent loading and the four agents), all Planned. `P3.9` must reconcile the role names of `P3.3` with the contract
- Open and unverified, stated in the contract: Windows import behavior, agent support in Codex, Pi and Antigravity, append-only versus replace-in-place for the ledger

## 2026-12-05 - The core is delivered from an installed copy, not from the clone (P2.8)
- installer/install.sh: `CORE_RULES.md` is copied to `~/.local/state/keel-core/copies/core-rules.md` on every run, and Claude Code imports that copy while the other harnesses get a block with its content. Before, the import pointed at the clone's own file, so editing `CORE_RULES.md` changed the operator's active rules in every session at once. Found by the operator, who stated the intent: everything a harness loads comes from an installed location outside the repository
- An `@import` that still points at the clone is reported as a `note` and left alone, since it is the operator's line; while it stays the core loads twice (installer/README.md)
- tests/test_installer.py: three new tests (no path of the clone reaches a harness, a stale copy is refreshed, a direct import of the clone is reported and kept) and four assertions moved to the installed copy. The suite is 57 tests, one skipped. Non-vacuity: against the previous installer, five tests fail
- README.md, installer/README.md, docs/context.md, docs/roadmap.md (`P2.8`) updated. Not done: the operator's own global rules file still imports the clone; moving it is a real run of the installer, which waits for the operator's go-ahead

## 2026-12-04 - Always on: the core, the persona and the ledger; everything else on demand
- The model, decided by the operator: `CORE_RULES.md` is the core - clear rules for any activity and the entry point to every module - and is always loaded with the persona (identity and adaptation to the operator) and the feedback ledger (the operator's feedback). Engram is the memory, as an MCP server. Specialized rules open on demand by activity: development today, through the `ai-governance` skill; security and design are planned modules
- CORE_RULES.md: new "Always loaded" section naming the persona, the ledger and Engram; the gate table routes by skill instead of repository-relative paths, which did not resolve from another project; rows for the planned `security-pentesting` and `design` skills; rule 6 points at the live ledger instead of a repository path
- installer/install.sh: delivers the always-on set instead of the full rules and `CORE.md`. The persona and the ledger are live files outside the clone (`~/.config/keel-core`, or `KEEL_LIVE_DIR`), created from the templates when missing and never overwritten. Claude Code imports a pointer file that names and imports each live file; a harness without imports gets a copy that names the live file, refreshed every run. An earlier always-on full-rules block is reported as a duplicate of the skill and left alone
- `design`: new planned domain (AGENTS.md, README.md, CORE.md, docs/context.md, roadmap step `P3.8`)
- tests/test_installer.py: the contract rewritten for the model - 21 tests, one of them against the real kit when `KEEL_TEST_KIT_DIR` is set, which passed. A mutation that lets the template overwrite a live file failed three tests
- Measured and recorded: the always-on set is 1343 words with the templates (about 2.1k tokens) and 2987 words with the development machine's live persona and ledger (about 4.7k tokens), above the Level 1 ceiling. The ledger grows with use; how it stays within budget is not decided
- README.md, CORE.md, AGENTS.md, docs/context.md, docs/roadmap.md (`P2.7` restated), installer/README.md, persona/PERSONA.template.md updated
- Corrected, found while testing in an isolated home: the earlier claim that OpenCode 2 ignores MCP entries in the legacy V1 shape was false. On opencode v2.4.4, `opencode mcp list` shows servers that exist only as V1 entries as connected. The installer added a V2 entry beside a V1 one, which would register the server twice; a V1 entry now counts as present and is respected (installer/install.sh, the legacy OpenCode test, installer/README.md, docs/context.md)

## 2026-12-04 - The installer delivers the always-on core and the skills (P2.7)
- installer/install.sh: `CORE_RULES.md` and `CORE.md` are delivered by the same `dev-governance-kit` run as the rules, as two more kits (`keel-core-rules`, `keel-core`) in the generated delivery config: an `@import` line each for Claude Code, a managed block each elsewhere. No change to the kit was needed; it already iterates several kits per target
- installer/install.sh: every shipped skill (today `ai-governance`) is copied into `~/.claude/skills/` (or inside `CLAUDE_CONFIG_DIR`), once into `~/.agents/skills/` for Codex, OpenCode and Pi, and into `~/.gemini/config/skills/` for Antigravity. A `.keel-core` file in each copy records the content hash: a copy Keel-core owns is refreshed when it differs from the clone, a same-named directory without it is respected and never removed
- Fixed while testing against the real kit: removing one of several `@import` lines left the blank separator line the kit adds, so uninstall did not restore an empty file. The removal now takes the separator with the line
- tests/test_installer.py: four new tests (core delivery, skill copies, a foreign skill respected, an outdated copy refreshed), and the real-kit test extended to the core. The suite is 49 tests, one skipped unless `KEEL_TEST_KIT_DIR` is set; the real-kit test passed. Mutations that overwrite a foreign skill or skip a refresh each failed one test
- Recorded, not decided: what a harness now receives always-on is `CORE_RULES.md`, `CORE.md` and the full 16 rules, about 3,000 words. That exceeds the core's own 3k-token Level 1 ceiling, `CORE_RULES.md` repeats ten of the rules, `CORE.md` describes this repository, and the gate table's repository-relative paths do not resolve from another project (installer/README.md, Known limits; docs/context.md)
- docs/context.md: the guard count in Known Issues still said eight after the previous change; corrected to nine
- docs/roadmap.md: `P2.7` marked Done. README.md, AGENTS.md, CORE.md, docs/context.md, installer/README.md updated; always-on set 1200 words

## 2026-12-04 - One command installs the rules, Context7 and Engram into five harnesses
- installer/install.sh: rewritten from a dependency check into the installer. For every harness it detects - Claude Code (CLI and desktop, which share their configuration), Codex, OpenCode, Pi and Antigravity CLI - it delivers the pinned development rules, registers the Context7 MCP server (remote) and the Engram MCP server (local), and installs the `engram` binary when it is missing: Homebrew if present, otherwise the latest GitHub release, checksum-verified
- MCP servers are registered through each harness's own CLI (`claude`, `codex`, `opencode`, `pi`), so a format change belongs to the harness. Antigravity documents no `mcp add` command, so its JSON file is edited directly
- The rules are delivered by the `dev-governance-kit` installer, their upstream owner, instead of a second implementation: Keel-core clones it pinned to commit `58deb64`, runs `npm ci`, and feeds it a delivery config generated for the detected harnesses with Keel-core's pinned rules as the source. Antigravity is one more entry in that config, with no change to the kit. The kit refreshes its own drifted blocks; Keel-core records only the blocks a run creates
- What already exists is respected and reported: an MCP server with the same name, a Claude Code import of another rules file. `--dry-run` writes nothing, every changed file is backed up first, a second run changes nothing, and `--uninstall` removes only what the installer recorded adding
- installer/README.md: the contract (`P2.2`) - targets, what it installs, what it respects, safety, what it does not do, and how it is verified
- tests/test_installer.py: new guard, twelve tests in a temporary home with stub CLIs and a stub `node` playing the kit; no network, no real configuration. One of them runs the real kit when `KEEL_TEST_KIT_DIR` is set and is skipped otherwise; it passed against the pinned commit. Non-vacuity was checked by mutation: removing the backup, overwriting a respected block and claiming a refreshed block each made one test fail. The suite is 45 tests, one skipped
- The flags were checked against `claude`, `opencode` v2.4.4 and `pi` 1.6.0 `--help`; the Codex and Antigravity commands come from their official documentation, because neither CLI is installed on the development machine
- Found while building it, recorded in docs/context.md: OpenCode 2 reads MCP servers only under `mcp.servers`, so the Context7 and Engram entries in the legacy V1 shape are ignored; the installer adds V2 entries beside them. The governance-kit blocks in the Codex and Pi rules files carry 15 rules where the pinned set has 16; the kit refreshes them on the next run
- Known limit: the pinned kit commit is on the kit's unpublished branch `feat/multi-harness-delivery`. Until it is pushed, the rules step fails unless `KEEL_KIT_DIR` points at a local clone
- Scope decided by the operator: reuse the kit's installer for the rules; Antigravity CLI instead of Gemini CLI (Google replaced it on 2026-06-18 for unpaid and Google One users), Engram as an MCP server only, existing entries respected, bash for the rest. The always-on core files and the skills are not installed; that is the new step `P2.7`
- docs/roadmap.md: `P2.2`, `P2.3`, `P2.4` marked Done; `P2.7` added; the next action is `P2.5`
- README.md, AGENTS.md, CORE.md, docs/context.md, docs/contracts.md: the installer documented as implemented; guard count nine; always-on set 1197 words

## 2026-12-04 - Stale facts corrected, and the class of defect that let them through
- A read-only review found ten statements that were no longer true. None was caught by the suite, because none is a path, a frontmatter field or a contradiction between two sections: they are numbers written by hand and steps described as open after they closed
- CORE.md: the integration section said the rule set was a manual copy with no synchronization mechanism, pending `P1.3`. `P1.3` is Done; the section now names the pinned import, the sync script and the guard, and the one gap that remains (the upstream is not watched)
- README.md, docs/context.md, docs/contracts.md: the suite has eight guards, not seven. `tests/test_semantic_contradiction.py` is now named wherever the guards are listed, and registered under the "verifiable" clause
- README.md: the guard-coverage line no longer describes `P4.7` as an open gap; it states what the eighth guard does and does not see, and that no guard checks a hand-written count
- README.md, CORE.md, docs/context.md: the always-on set is 1170 words by `wc -w` (was documented as 1140, already stale before this change)
- docs/context.md, docs/roadmap.md: the governance domain ships 5 templates, not 6 (the sixth was the duplicate rule set removed by `P1.3`); the 2026-11-02 work is 12 commits, not 13, so 10 lack an entry, not 11
- docs/context.md: the planned domains are described as absent on a fresh checkout instead of as empty directories; a Known Issue already resolved (the Profile A cross-reference in rule 6) removed; the always-on split recorded as a deviation from upstream
- skills/ai-governance/SKILL.md: the rule set is no longer called always-on, since Keel-core serves it on demand. The imported `development-rules.md` and `MANIFESTO.md` still say always-on: the first is pinned by sha256 and both are upstream text, so the deviation is recorded rather than edited into them
- persona/PERSONA.template.md: removed two false claims - that a `persona` skill loads it (none exists) and that git ignores the operator's copy (no ignore rule covers it)
- docs/roadmap.md: the Status Overview now lists `P4.3` and `P4.7` among the completed steps
- Open, recorded not fixed: hand-written counts have no guard, so this class of defect can recur

## 2026-11-26 - The guard that reads meaning, and the way it was built wrong first
- `tests/test_semantic_contradiction.py`: new guard. It splits every in-scope document into sections, classifies each as affirmative or negative, extracts the enumerable items each section claims, and fails when an affirmative and a negative section share at least three compound items. `docs/changelog.md` is out of scope because history repeating itself is its purpose, and `tests/` because a measurement names the value it measures
- `docs/roadmap.md`: `P4.7` marked Done
- **It was built wrong first, and the way is recorded because it is the useful part.** The first version split sections on Markdown headings only, and passed both its green check and its own non-vacuosity fixture. The non-vacuosity fixture was a *reconstruction* of the defect, so it passed. The real `README.md` defect puts "Works today:" and "Does not work today:" as plain colon lines inside one `## Current state` heading, so the guard saw a single neutral section and detected nothing. The defect was re-introduced into the real file to prove it: the guard failed, naming the five shared items. A non-vacuosity fixture proves the code runs; only the real defect proves the guard measures the thing it names
- `README.md` is unchanged from the correction in `914a02c`; it was temporarily mutated to run the real-defect proof and restored with `git checkout`
- The suite is 33 tests, all green. The guard reads only tracked files and one temporary file, so it measures the same tree on a fresh checkout
- Declared limit, in the module docstring: the guard measures the signature of this defect class — one fact affirmed and denied — not contradiction in general. No mechanical check decides truth on its own

## 2026-11-26 - A README that contradicted itself, and the guard class that cannot see it
- `README.md`: corrected a real contradiction. The same seven guards were listed under "Works today" (line 49) and again under "Does not work today" (line 52), so the suite was documented as both working and not working in the same section. The line now states what is true: the guards cover what exists on disk and they pass, they do not cover the planned domains and agents, and they are all syntactic
- `docs/roadmap.md`: new step `P4.7`, "Guard: semantic contradiction in documentation". The seven guards check paths, frontmatter, domains, names, commands and hashes; none of them reads meaning, so a sentence contradicting the sentence above it passes the whole suite. The acceptance criterion is the corrected README plus a guard that is not vacuous and stays green on a fresh checkout
- `docs/roadmap.md`: `P3.1` now names one further unit of the planned `best-practices-development` domain — `semantic-doc-review`, the practice of checking prose for self-contradiction — marked Planned in the row and absent from disk until it lands, so the named-skills guard keeps passing
- The proposal came from a read-only review of this repository; the review also checked the always-on rule copy installed at `~/.config/opencode/AGENTS.md` against the declared `development-rules.sha256`. The hashes differ, the rule text does not: 16 of 16 rules are byte-identical in their lines. No drift, only envelope formatting. Recorded here because the difference is a false positive waiting to happen if the check is ever extended to the install
- Nothing was pushed. The branch `feat/docs-truth-pass` is the published one, so these changes stay local until the operator decides

## 2026-11-14 - The core is public, and the guards now run on every push
- The public repository now exists at `https://github.com/juanvs23/Keel-core`. GitHub detects the license as Apache-2.0 from the repository's own `LICENSE`
- Both branches were pushed: `main` is the default branch and still holds the old tree; the current work - Phase 0, all of Phase 1, `P1.11` and the publication decision - lives on `feat/docs-truth-pass` and has not been merged into `main`
- The first push to `main` produced no CI run because GitHub Actions was still enabling on the freshly created repository. The `feat/docs-truth-pass` push produced the first GitHub Actions run of the guard suite, and it was green: the proof `P1.10` was waiting for
- Branch protection is active on `main`: the `Guard suite` status check is required in strict mode, pull requests are required, zero approving reviews are needed so a solo maintainer is not deadlocked, administrators are included, and force-pushes and deletions are disabled
- docs/roadmap.md: `P2.1` marked Done; the Distribution table, Active line and next actions now record the public remote, the pending merge decision and `P2.2` as the next technical step
- docs/contracts.md: the CI-execution gap is closed. The clause "always seeking truth and efficiency" is now Verified by the executed workflow and the required branch-protection check; the unenforceable human approval of sensitive paths is restated as a standing review gap
- docs/context.md, README.md, CORE.md: the repository is documented as published, with the guard suite running on every push and pull request and the missing package and harness installation still named as gaps

## 2026-11-14 - The core is public, and the remote is the next action
- The operator decided that Keel-core is a public project under Apache 2.0. `LICENSE` contains the Apache License 2.0 text
- docs/roadmap.md: the decision is recorded in the distribution table and in `P2.1`; the distribution state now distinguishes the public target from the factual absence of a git remote
- docs/context.md, README.md: the public target is recorded while the repository remains unpublished: no git remote, no npm package and no implemented harness installation
- `P2.1` moves from Planned to Next because the public remote and first push still do not exist; the remaining action is to create the remote and push the branch after the operator provides the destination and authorizes publication
- No git remote was created and nothing was pushed in this work unit

## 2026-11-14 - Every skill declares its sources of record
- tests/test_declared_sources.py: new guard. Every shipped skill has a `## Sources` section, every URL in every Markdown file in its skill body is declared there, and every declared source is used outside the source list. The guard also proves it is not vacuous, and it reads local files only
- skills/ai-governance/SKILL.md: new `## Sources` section declaring the Agent Skills open standard (`https://agentskills.io/specification.md`) and the changelog format (`https://keepachangelog.com/en/1.1.0/`). The inline citations remain, so each declaration points to a standard the skill actually relies on
- docs/roadmap.md: `P1.11` marked Done; the Phase 1 status and the next immediate action now point to the publication decision (`P2.1`)
- docs/contracts.md: the clause "we do not reinvent the wheel" is now Verified for the one pinned rule-set copy and the declared sources of record; the registry counts were updated
- docs/context.md, README.md: the guard count updated to seven and the declared-sources guard named
- `P1.11` declares the external standards a skill cites, but it does not watch the upstream: `dev-governance-kit` is still re-imported by its owner on demand, with no mechanical check for upstream changes

## 2026-11-13 - The suite runs from one command, and the CI runs that one
- tools/run-guards.sh: new. The canonical command has an owner now: the script writes it once, runs it from the repository root whatever the current directory is, and resolves the interpreter and the locked dependencies through `uv`
- .github/workflows/guards.yml: new. The suite runs on every push and on every pull request, through the script. The third-party action is pinned to a commit SHA as its own documentation recommends; the first-party action uses its major tag
- The command was written in three documents and the CI would have been a fourth copy. A rule that has to be repeated in three places has no owner, and an owner is what keeps the documentation, the CI and the developer from drifting apart: one of the copies is eventually wrong, and the wrong one is the one the CI runs
- tests/test_canonical_command.py: new guard. The command is written once, in its owner; no document or workflow may repeat it; the documents that say how to run the suite must name the owner; and the CI must run the owner. The guard itself and `docs/changelog.md` are out of scope: a measurement has to name the value it measures, and the changelog records what used to be
- The workflow cannot run anywhere yet, because the repository has no remote. GitHub Actions reports a failure; what blocks a merge is branch protection on the remote, which is the publication decision (`P2.1`). The acceptance criterion of `P1.10` said "blocks the push", which was an assumption nobody had checked
- docs/roadmap.md: `P1.10` marked Done; the Phase 1 exit criteria now state what the workflow can and cannot prove until the repository is published
- docs/contracts.md: the gap "nothing runs the suite automatically" is restated - the workflow exists, nothing executes it - with the slot `P2.1`
- AGENTS.md, README.md, docs/context.md: the command now points at its owner

## 2026-11-13 - Every skill the roadmap names is accounted for
- tests/test_named_skills.py: new guard. The roadmap's skill inventory declares every skill the core has or plans: a skill marked `Implemented` exists on disk, a skill marked `Planned` need not, every skill on disk is in the inventory, and a skill named in the prose of a roadmap row exists unless that row marks it planned
- A skill's identity is its directory name, which the frontmatter guard already enforces, so this guard does not re-implement YAML parsing
- The prose rule was calibrated against the roadmap: a name counts only when it follows the word "skills" directly. The first attempt was looser and picked up `name` from the frontmatter fields of the P1.1 row - a field name is not a skill
- docs/roadmap.md: the section "Planned skills by domain" became "Skills by domain" and now carries the one skill that exists, `ai-governance`, marked `Implemented`. A roadmap that lists only what does not exist yet cannot be checked against the tree
- docs/roadmap.md: `P1.7` marked Done
- docs/contracts.md: the clause "simpler, measurable and verifiable for everyone, with tests where they can be made" is verified for what the core ships; the gap about named skills is closed and the counts in the registry updated
- docs/context.md, README.md: the guard count updated (five)

## 2026-11-13 - The declared domains and the tree agree
- tests/test_declared_domains.py: new guard. `AGENTS.md` owns the domain list, and the tree must agree with it in both directions: a domain declared `Implemented` exists and holds at least one file; a domain declared `Planned` may be absent - git cannot track an empty directory, so a fresh checkout does not have it - and holds no files when it is present; and every directory under `skills/` holding files is declared
- Content means tracked files plus untracked files that are not ignored. Ignored files are caches, not a domain. Without git metadata the filesystem is the only source of truth
- The three planned domains were real directories holding no files: declaring them `Planned` is honest, declaring them `Implemented` would have been a lie, and a guard that demanded the directory to exist would have failed on every fresh checkout
- docs/roadmap.md: `P1.6` marked Done
- docs/contracts.md: the clause "always seeking truth and efficiency" gained its first verification; the gap "the declared domains are not checked against the tree" is closed and replaced by the one about named skills
- docs/context.md, README.md, CORE.md: the guard count and the always-on word count updated (1140 words)

## 2026-11-13 - The guards survive a fresh checkout
- The documented-paths guard was run against a fresh checkout and failed on four paths: the three planned domains in `AGENTS.md`, and `agents/` in the Phase 3 exit criteria of the roadmap. Git cannot track an empty directory, so those paths exist in a working tree and do not exist in a clone. A guard that fails on a clean clone is a guard that gets disabled
- The four defects were fixed in the documents, not in the guard: each planned domain now marks its own absence on the line that names it, and the Phase 3 exit criteria says those criteria are not met yet
- AGENTS.md: the planned-domains list states that a fresh clone does not have those directories, instead of claiming the directories exist
- docs/roadmap.md: the Phase 1 exit criteria now require the suite to be green on a fresh checkout, and the acceptance criterion of `P1.8` says the same

## 2026-11-13 - The documentation is checked against the tree
- tests/test_documented_paths.py: new guard. Every path named in the documentation must resolve, unless the line that names it marks it absent with the words the repository already uses - planned, reserved, empty, untracked, removed - or a negation right before the token. `docs/changelog.md` is out of scope: it records what used to be, and rewriting history to satisfy a path checker is the lie this guard exists to prevent
- The guard found four real defects on its first run, all fixed in the documentation and not in the guard: `AGENTS.md` and `installer/README.md` named `opencode.json` without saying it is a harness config, now `~/.config/opencode/opencode.json`; two bare file names in the roadmap, `SKILL.md` and `development-rules.sha256`, now the paths they mean
- docs/context.md: the stale claim that the rule set lives in three byte-identical copies removed - it was left over from the previous work unit and contradicted the pinned import on the very next line
- docs/roadmap.md: `P1.8` marked Done
- docs/contracts.md: the clause "simpler, measurable and verifiable" now has a second verification; its slot list updated
- The always-on set is unchanged at 1134 words

## 2026-11-13 - One owner for the rule set
- skills/ai-governance/templates/development-rules.md: removed. The rule set lived in this repository three times, byte-identical: one rule with no owner
- skills/ai-governance/development-rules.sha256: new. Pins the imported copy by sha256, so a local edit is detectable and a re-import is visible in the diff
- tools/sync-governance-rules.sh: new. The only sanctioned way to re-import the rule set; takes the upstream path as an argument so the repository carries no machine path, and refuses an import that does not carry the sixteen rules
- tests/test_rule_set_integrity.py: new guard. Fails when the rule set drifts from its pin, when a second copy reappears, or when the import stops carrying the sixteen numbered rules
- skills/ai-governance/SKILL.md: ownership and mechanism recorded; the machine path in its "Source of truth" line replaced by the upstream name, which closes that part of `P4.3`
- docs/context.md: the upstream owner and the pinned import recorded, with the remaining gap stated - the upstream itself is not watched, only the import is pinned
- docs/contracts.md: the clause "we do not reinvent the wheel" now has partial verification; its slot list updated
- docs/roadmap.md: `P1.2`, `P1.3` and `P1.9` marked Done; `P4.3` closed as well, because removing the machine path from the skill was part of recording the ownership - its acceptance criterion no longer quotes the paths it forbids, which would have made a future path guard trip over its own wording

## 2026-11-13 - The core as a gate
- CORE_RULES.md: the credo completed with its fifth clause - the remedy - and a routing table that makes the on-demand layer reachable from the always-on core
- docs/contracts.md: new registry. Every clause of the credo mapped to the rules that carry it, the guard that verifies it, and the gaps registered with their slots. One clause has partial verification and four have none; all sixteen upstream rules serve at least one clause
- CORE.md, README.md: `docs/contracts.md` added to the entry points and the structure
- docs/context.md: the credo, the gate table and the registry recorded as implemented; the guard-coverage gap now points at the registry
- docs/roadmap.md: new steps `P1.12` (gate table) and `P1.13` (contract registry), both Done; the Phase 1 exit criteria now require a registry row per clause
- The always-on set grows from 998 to 1134 words, still under the 3k ceiling

## 2026-11-13 - The core credo
- CORE_RULES.md: the credo landed as "The point", the single statement of intent in the repository and the direction every rule below it serves
- CORE.md, README.md, docs/context.md, skills/ai-governance/SKILL.md: point to the credo instead of restating the intent, so the statement has a single owner
- The always-on set grows from 950 to 998 words, still under the 3k ceiling

## 2026-11-13 - The project's intent, written down
- CORE.md, README.md, docs/context.md: the intent of the project stated in the entry points - prevent bad practice, doubt every claim, verify against current sources, analyze before acting, treat every failure as part of the process, and fix the defect rather than the measurement
- docs/roadmap.md: Phase 1 retitled from "enforceable" to "checkable", because a check is evidence and not enforcement; the phase rule now states that a failing guard is fixed in the defect and never in the assertion (upstream rule 16)
- docs/roadmap.md: new step `P1.11` - Sources of record, which operationalizes rule 2: every external standard a skill relies on is declared with its URL, and a guard fails when a skill cites a URL it does not declare

## 2026-11-13 - Controlled Python toolchain with uv
- pyproject.toml: uv-managed project metadata; no build system and no runtime dependencies, because Keel-core ships Markdown, not a library
- uv.lock: the locked resolution, so the suite never depends on what happens to be installed on a given machine
- .python-version: pins CPython 3.14 for the development environment
- .gitignore: `.venv/` added
- README.md, AGENTS.md: the canonical command is now `uv run python -m unittest discover -s tests -v`
- docs/context.md: the Python toolchain recorded as implemented, uv added to the tools
- docs/roadmap.md: P1.4 restated with the uv-managed command and its locked dependencies

## 2026-11-13 - Loadable governance skill (P1.1, P1.4, P1.5)
- skills/ai-governance/SKILL.md: YAML frontmatter following the Agent Skills open standard (`name` matching the directory name, `description` stating what it does and when it applies, `license`, and the repository's `status`/`contract`/`tools` under `metadata`); the body no longer claims the rules are "propagated to Keel-core via sync", because no sync mechanism exists
- tests/test_skill_frontmatter.py: new guard for the frontmatter contract - required fields, naming rules, directory match, description bounds, optional field shapes, and a check that the guard is not vacuous on an empty tree
- tests/: test runner skeleton; the canonical command is `python3 -m unittest discover -s tests -v`
- README.md: canonical test command and updated current state
- AGENTS.md: canonical test command declared
- docs/context.md: implementation status and known issues updated (the missing frontmatter deviation is closed)
- docs/roadmap.md: `P1.1`, `P1.4` and `P1.5` marked Done; a `State` column added to every phase table

## 2026-11-13 - Documentation honesty pass
- README.md: ecosystem marked unpublished (no git remote); downstream repos marked planned; domains marked implemented/planned; empty `agents/` and `tools/` marked reserved; `npm run setup` removed (no npm package, no `package.json`); installer described as a dependency check; "Current state" section added; downstream licenses marked undecided
- AGENTS.md: three contentless domains moved to "Planned"; delegation roles marked as planned with `agents/` empty; harness paths marked as installer targets
- CORE.md: always-on set given its measured size; levels and domains given real states; the frontmatter gap in `skills/ai-governance/SKILL.md` stated; integration no longer claims submodule or npm consumption; `persona/` declared a global component
- CORE_RULES.md: Development Gate rewritten against the real upstream mapping (condensed 1, 5, 6, 9, 10, 12-16; omitted 2, 3, 4, 7, 8, 11); dead `skills/best-practices-development/*` reference removed; Profile A dual-write cross-reference to `live/FEEDBACK-LEDGER.md` added to rule 6
- installer/README.md: "installs missing components via package managers" removed; explicit list of what the script does and does not do added
- docs/context.md: implementation status table added; upstream owner, downstream consumer, guard, work unit and planned added to the vocabulary; ten repository deviations recorded as Known Issues
- docs/roadmap.md: replaced with an itemized per-step plan (Phases 0-4) with acceptance criteria, file lists and dependencies; the domain and path guards (P1.6, P1.8) were corrected to tolerate planned-but-absent paths, which a fresh clone does not contain
- docs/changelog.md: this entry
- Deferred to the roadmap, recorded not forgotten: the missing frontmatter in `skills/ai-governance/SKILL.md` (`P1.1`) and the duplicated rules file (`P1.3`)

## 2026-11-02 - Initialization
- Created Keel-core repository
- Bootstrap AGENTS.md, README.md, .gitignore, LICENSE Apache 2.0
- Docs: context, roadmap, changelog
- Initial structure for 4 domains
- Ecosystem: Keel-core → xms-keel (stable) / coltman-keel (modern)

## 2026-11-02 - Backfill: the commits of the first day that had no entry (P4.4)
Written on 2026-12-07 from `git show --stat` of each commit, so it records what each one changed and nothing about why beyond what its message says. The first two commits are the entries "Initialization" and "Documentation English" below.
- 4a6c646 chore: rename to Keel-core, add Apache 2.0 license, define the xms-keel and coltman-keel ecosystem (covered by "Initialization")
- ad95c12 feat(ai-governance): `skills/ai-governance/` gained `MANIFESTO.md`, `SKILL.md` and `development-rules.md` (234 lines), imported from dev-governance-kit
- 82f7f6b feat(ai-governance): the persona template and five templates (changelog, e2e-evidence, project AGENTS, README, roadmap) under `skills/ai-governance/`, plus a second copy of `development-rules.md` under `templates/` (the duplicate that `P1.3` removed later)
- 4e17f1c feat: `CORE.md` added as the main entry file (38 lines)
- 95aff64 feat(core): `CORE_RULES.md` added with the global rules and the development gate (24 lines)
- 065c954 chore: the persona template moved from `skills/ai-governance/persona/` to `persona/`, with no content change
- 1d6adfc feat(core): `live/FEEDBACK-LEDGER.md` added for the cross-project memory of Profile A (33 lines)
- f236ad7 docs: four example entries added to the feedback ledger
- b63b76f feat(installer): `installer/install.sh` gained 24 lines for Engram, CodeGraph and Context7, and `installer/README.md` 14 (the installer was rewritten later; `P2.2` records what it does today)
- 1eb4be3 docs: `docs/roadmap.md` updated with the status and the next actions of that day

## 2026-11-02 - Documentation English
- Translated all documentation and artifacts to English
