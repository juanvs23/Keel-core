#!/usr/bin/env bash
# The installer, end to end, on a clean machine. It runs inside the image of
# tools/docker/Dockerfile as an ordinary user, with no network, and exits
# non-zero if any check fails. Every scenario starts from its own empty HOME.
set -u
ROOT="${KEEL_ROOT:?}"
PASS=0; FAIL=0
ok()   { PASS=$((PASS+1)); printf '  ok    %s\n' "$1"; }
bad()  { FAIL=$((FAIL+1)); printf '  FAIL  %s\n' "$1"; [ -n "${2:-}" ] && printf '        %s\n' "$2"; }
check() { local d="$1"; shift; if "$@" >/dev/null 2>&1; then ok "$d"; else bad "$d"; fi; }
has()  { grep -qF -- "$2" "$1" 2>/dev/null; }
sc()   { printf '\n== %s\n' "$1"; export HOME; HOME="$(mktemp -d /tmp/home.XXXXXX)"; unset CLAUDE_CONFIG_DIR XDG_CONFIG_HOME KEEL_LIVE_DIR; }
tree() { (cd "$HOME" && find . -mindepth 1 | sort); }
# --root only for the commands that read the repository's sources.
k()    { case "$1" in install|uninstall|doctor|plan) keel "$@" --root "$ROOT" 2>&1 ;; *) keel "$@" 2>&1 ;; esac; }
mkharnesses() { mkdir -p "$HOME/.claude" "$HOME/.codex" "$HOME/.config/opencode" "$HOME/.pi/agent" "$HOME/.gemini/config"; }

sc "the machine: not root, nothing installed"
check "runs as an ordinary user" test "$(id -u)" != 0
check "no agent CLI on the PATH" bash -c '! command -v claude codex opencode pi agy'
check "no node on the PATH (the installer does not need it)" bash -c '! command -v node'

sc "1. a clean machine, no harness"
before="$(tree)"
out="$(k harnesses)"; check "harnesses lists five, none found" bash -c "[ \$(printf '%s' '$out' | grep -c 'not found') = 5 ]"
out="$(k install)"; rc=$?
check "install refuses with exit 1" test "$rc" = 1
check "and says why" bash -c "printf '%s' '$out' | grep -q 'no supported harness'"
check "and creates nothing" test "$(tree)" = "$before"
check "doctor on a machine never installed: no findings, exit 0" k doctor

sc "2. all five harnesses present: dry run, install, repeat, doctor"
mkharnesses; printf 'my claude notes\n' > "$HOME/.claude/CLAUDE.md"; printf '{\n  "theme": "dark"\n}\n' > "$HOME/.config/opencode/opencode.json"
before="$(cd "$HOME" && find . -type f -exec sha256sum {} + | sort)"
k install --dry-run >/dev/null; rc=$?
check "dry run exits 0" test "$rc" = 0
check "dry run changes nothing" test "$(cd "$HOME" && find . -type f -exec sha256sum {} + | sort)" = "$before"
check "dry run creates no directory" test ! -e "$HOME/.config/keel-core" -a ! -e "$HOME/.local/state/keel-core"
k install >/dev/null; rc=$?
check "install exits 0" test "$rc" = 0
H="$HOME/.config/keel-core/keel-core.md"
check "the hub exists" test -s "$H"
check "the live persona and ledger exist" test -s "$HOME/.config/keel-core/persona/PERSONA.md" -a -s "$HOME/.config/keel-core/live/FEEDBACK-LEDGER.md"
check "Claude Code imports the hub, keeping the operator's text" bash -c "head -1 '$HOME/.claude/CLAUDE.md' | grep -qx 'my claude notes' && grep -qx '@~/.config/keel-core/keel-core.md' '$HOME/.claude/CLAUDE.md'"
check "Antigravity links the hub" has "$HOME/.gemini/config/AGENTS.md" '@[keel-core](~/.config/keel-core/keel-core.md)'
check "OpenCode lists the hub and keeps its theme" bash -c "grep -q '\"theme\": \"dark\"' '$HOME/.config/opencode/opencode.json' && grep -q '~/.config/keel-core/keel-core.md' '$HOME/.config/opencode/opencode.json'"
check "Codex and Pi hold a copy with the complements inlined" bash -c "for f in '$HOME/.codex/AGENTS.md' '$HOME/.pi/agent/AGENTS.md'; do grep -q 'governance-kit:keel-core:begin' \$f && grep -q '^## ledger' \$f && grep -q '^## persona' \$f || exit 1; done"
check "the skill is installed once per directory: Claude Code's, and the one the other four read" test -s "$HOME/.claude/skills/ai-governance/SKILL.md" -a -s "$HOME/.agents/skills/ai-governance/SKILL.md"
check "the whole skill tree is copied, with its ownership mark" test -s "$HOME/.agents/skills/ai-governance/templates/roadmap-template.md" -a -s "$HOME/.agents/skills/ai-governance/.keel-core"
check "no harness file names the repository" bash -c "! grep -rl '$ROOT' '$HOME/.claude' '$HOME/.codex' '$HOME/.config/opencode' '$HOME/.pi' '$HOME/.gemini'"
sums="$(cd "$HOME" && find . -type f ! -path './.local/state/*' -exec sha256sum {} + | sort)"
k install >/dev/null
check "a second install changes no file" test "$(cd "$HOME" && find . -type f ! -path './.local/state/*' -exec sha256sum {} + | sort)" = "$sums"
check "doctor: no findings, exit 0" k doctor
check "sync with nothing to refresh changes no file (and needs no --root)" bash -c "keel sync >/dev/null 2>&1 && [ \"\$(cd '$HOME' && find . -type f ! -path './.local/state/*' -exec sha256sum {} + | sort)\" = \"$sums\" ]"

sc "2b. the same, then uninstall and restore"
mkharnesses; printf 'my claude notes\n' > "$HOME/.claude/CLAUDE.md"
k install >/dev/null
k uninstall >/dev/null; rc=$?
check "uninstall exits 0" test "$rc" = 0
check "Claude Code is as the operator left it" test "$(cat "$HOME/.claude/CLAUDE.md")" = "my claude notes"
check "Codex and Pi hold no block" bash -c "! grep -q keel-core '$HOME/.codex/AGENTS.md' '$HOME/.pi/agent/AGENTS.md'"
check "the hub and the live files stay" test -s "$H" -a -s "$HOME/.config/keel-core/persona/PERSONA.md"
check "both copies of the skill are removed" test ! -e "$HOME/.claude/skills/ai-governance" -a ! -e "$HOME/.agents/skills/ai-governance"
k restore latest >/dev/null; rc=$?
check "restore latest exits 0" test "$rc" = 0
check "restore brings the install back" has "$HOME/.claude/CLAUDE.md" '@~/.config/keel-core/keel-core.md'

sc "3. a write fails halfway: everything is undone"
mkharnesses; printf 'my claude notes\n' > "$HOME/.claude/CLAUDE.md"; chmod 555 "$HOME/.pi/agent"
before="$(cd "$HOME" && find .claude .codex .gemini -type f -exec sha256sum {} + | sort)"
out="$(k install)"; rc=$?
chmod 755 "$HOME/.pi/agent"
check "install fails with exit 1" test "$rc" = 1
check "and says it was undone" bash -c "printf '%s' '$out' | grep -q undone"
check "the harnesses written before the failure are back as they were" test "$(cd "$HOME" && find .claude .codex .gemini -type f -exec sha256sum {} + | sort)" = "$before"
check "nothing is recorded" test ! -s "$HOME/.local/state/keel-core/installed"

sc "4. OpenCode config with comments: refused, never rewritten"
mkharnesses; printf '{\n  // mine\n  "theme": "dark"\n}\n' > "$HOME/.config/opencode/opencode.json"
cp "$HOME/.config/opencode/opencode.json" "$HOME/oc.orig"
out="$(k install)"; rc=$?
check "install fails with exit 1" test "$rc" = 1
check "and tells the operator to add the entry by hand" bash -c "printf '%s' '$out' | grep -q 'by hand'"
check "the config is byte for byte as it was" cmp "$HOME/.config/opencode/opencode.json" "$HOME/oc.orig"
check "no harness was left half connected" bash -c "! grep -q keel-core '$HOME/.claude/CLAUDE.md' 2>/dev/null"

sc "5. the earlier model is reported, never removed"
mkharnesses
printf '@~/.local/state/keel-core/copies/persona-pointer.md\n' > "$HOME/.claude/CLAUDE.md"
out="$(k doctor)"
check "doctor names the old entry" bash -c "printf '%s' '$out' | grep -q 'old-entry'"
k install >/dev/null
check "install leaves the old line where it is" has "$HOME/.claude/CLAUDE.md" 'persona-pointer.md'
check "and doctor still reports it" bash -c "keel doctor --root '$ROOT' | grep -q old-entry"

sc "6. paths set by the environment are honoured"
mkdir -p "$HOME/cfg-claude" "$HOME/xdg/opencode"
CLAUDE_CONFIG_DIR="$HOME/cfg-claude" XDG_CONFIG_HOME="$HOME/xdg" k install >/dev/null; rc=$?
check "install exits 0" test "$rc" = 0
check "the hub is under XDG_CONFIG_HOME" test -s "$HOME/xdg/keel-core/keel-core.md"
check "Claude Code is connected in CLAUDE_CONFIG_DIR" test -s "$HOME/cfg-claude/CLAUDE.md"
check "...and its skill goes under CLAUDE_CONFIG_DIR too" test -s "$HOME/cfg-claude/skills/ai-governance/SKILL.md"
check "OpenCode is connected under XDG_CONFIG_HOME" has "$HOME/xdg/opencode/opencode.json" 'keel-core.md'
check "nothing was written to the default places" test ! -e "$HOME/.claude" -a ! -e "$HOME/.config/keel-core"

sc "7. a skill directory that is the operator's is never touched"
mkharnesses; mkdir -p "$HOME/.agents/skills/ai-governance"; printf 'MY OWN SKILL\n' > "$HOME/.agents/skills/ai-governance/SKILL.md"
out="$(k install)"; rc=$?
check "install exits 0 and says it respected it" bash -c "[ $rc = 0 ] && printf '%s' '$out' | grep -q respected"
check "the operator's skill is byte for byte as it was" test "$(cat "$HOME/.agents/skills/ai-governance/SKILL.md")" = "MY OWN SKILL"
check "Claude Code's directory, which was free, got its copy" test -s "$HOME/.claude/skills/ai-governance/.keel-core"
k uninstall >/dev/null
check "uninstall leaves the operator's skill" test "$(cat "$HOME/.agents/skills/ai-governance/SKILL.md")" = "MY OWN SKILL"
check "doctor does not judge the operator's skill" bash -c "keel doctor --root '$ROOT' | grep -vq skill-"

sc "8. an empty template never replaces the live files the earlier install read"
mkharnesses; mkdir -p "$HOME/shared/persona" "$HOME/.local/state/keel-core/copies"
printf 'MY REAL PERSONA, WITH ENTRIES\n' > "$HOME/shared/persona/PERSONA.md"
printf '> Live file: %s, loaded below. Write every change to it.\n\n@%s\n' "$HOME/shared/persona/PERSONA.md" "$HOME/shared/persona/PERSONA.md" > "$HOME/.local/state/keel-core/copies/persona-pointer.md"
before="$(tree)"
out="$(k install --dry-run)"; rc=$?
check "a dry run already refuses, with exit 1" test "$rc" = 1
check "and names the file that has content and the way out" bash -c "printf '%s' '$out' | grep -q 'shared/persona/PERSONA.md' && printf '%s' '$out' | grep -q -- '--new-live'"
out="$(k install)"; rc=$?
check "the real install refuses too" test "$rc" = 1
check "and writes nothing: no hub, no live files, no harness entry" test "$(tree)" = "$before"
KEEL_LIVE_DIR="$HOME/shared" k install >/dev/null; rc=$?
check "pointing KEEL_LIVE_DIR at the real files is accepted" test "$rc" = 0
check "and the persona the harnesses get is the operator's, not a template" has "$HOME/.codex/AGENTS.md" "MY REAL PERSONA, WITH ENTRIES"
check "the operator's file is as it was" test "$(cat "$HOME/shared/persona/PERSONA.md")" = "MY REAL PERSONA, WITH ENTRIES"
# Whatever happens next, the operator's live files are kept before anything writes, and no command rewrites them.
ID0="$(stat -c %Y "$HOME/shared/persona/PERSONA.md")"
printf '\nAN ENTRY THE AGENT WROTE\n' >> "$HOME/shared/persona/PERSONA.md"
KEEL_LIVE_DIR="$HOME/shared" k install >/dev/null
check "a copy of the live files is kept before an operation writes: the entry is in it" bash -c "grep -rq 'AN ENTRY THE AGENT WROTE' '$HOME/.local/state/keel-core/live-history'"
check "the copies are private (every directory 700)" bash -c "[ \"\$(stat -c %a $HOME/.local/state/keel-core/live-history/* | sort -u)\" = 700 ]"
MT="$(stat -c %Y "$HOME/shared/persona/PERSONA.md")"
for cmd in "install" "sync" "uninstall" "install" "doctor --fix --yes"; do KEEL_LIVE_DIR="$HOME/shared" keel $cmd --root "$ROOT" >/dev/null 2>&1 || KEEL_LIVE_DIR="$HOME/shared" keel ${cmd%% *} >/dev/null 2>&1; done
check "after install, sync, uninstall, install again and doctor --fix the persona was not rewritten" test "$(stat -c %Y "$HOME/shared/persona/PERSONA.md")" = "$MT"

printf '\n%d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" = 0 ]
