#!/usr/bin/env bash
# What a real harness loads after `keel install`, read from the request it sends
# to its model (a fake endpoint that records it). Runs in the image of
# tools/docker/Dockerfile.harnesses, as an ordinary user, with no network.
set -u
ROOT="${KEEL_ROOT:?}"
PASS=0; FAIL=0
ok()  { PASS=$((PASS+1)); printf '  ok    %s\n' "$1"; }
bad() { FAIL=$((FAIL+1)); printf '  FAIL  %s\n' "$1"; }
check() { local d="$1"; shift; if "$@" >/dev/null 2>&1; then ok "$d"; else bad "$d"; fi; }
sc()  { printf '\n== %s\n' "$1"; }

CORE="Core Rules - Keel-core"          # a line of the core
PERSONA="MARKER_PERSONA_7f3a"
LEDGER="MARKER_LEDGER_91c2"
SKILL="Governance rules for AI-assisted development"   # the description of the installed skill

reset() { rm -rf "$HOME/.config" "$HOME/.local/state" "$HOME/work" "$HOME/.claude" "$HOME/.codex" "$HOME/.pi" "$HOME/.gemini"; mkdir -p "$HOME/work"; : > /tmp/mock.log; }
mark()  { printf '\n%s\n' "$PERSONA" >> "$HOME/.config/keel-core/persona/PERSONA.md"; printf '\n%s\n' "$LEDGER" >> "$HOME/.config/keel-core/live/FEEDBACK-LEDGER.md"; }
mock()  { MOCK_LOG=/tmp/mock.log node /opt/mock/mock.js & MOCK=$!; sleep 1; }
unmock(){ kill "$MOCK" 2>/dev/null; wait "$MOCK" 2>/dev/null; }
sent()  { grep -c -F -- "$1" /tmp/mock.log; }   # requests whose body holds the text

sc "OpenCode $(opencode --version 2>/dev/null)"
PROVIDER='"provider":{"mock":{"npm":"@ai-sdk/openai-compatible","name":"mock","options":{"baseURL":"http://127.0.0.1:9999/v1","apiKey":"x"},"models":{"m":{"name":"m"}}}},"model":"mock/m"'
reset; mkdir -p "$HOME/.config/opencode"; printf '{%s}\n' "$PROVIDER" > "$HOME/.config/opencode/opencode.json"
keel install --root "$ROOT" >/dev/null 2>&1; mark
check "OpenCode reads the installed config (debug config lists the hub)" bash -c "opencode debug config 2>&1 | grep -q 'keel-core/keel-core.md'"
mock; (cd "$HOME/work" && timeout 90 opencode run "say hi" >/dev/null 2>&1); unmock
check "the core reaches the model"    test "$(sent "$CORE")"    -ge 1
check "the persona reaches the model" test "$(sent "$PERSONA")" -ge 1
check "the ledger reaches the model"  test "$(sent "$LEDGER")"  -ge 1
check "the skill reaches the model (its description, from ~/.agents/skills)" test "$(sent "$SKILL")" -ge 1

# Control: the defect found on 2026-12-07. With only the hub in the list the
# persona must NOT arrive; if it does, OpenCode started following includes and
# the installer can go back to a single entry.
reset; mkdir -p "$HOME/.config/opencode"; printf '{%s}\n' "$PROVIDER" > "$HOME/.config/opencode/opencode.json"
keel install --root "$ROOT" >/dev/null 2>&1; mark
printf '{%s,"instructions":["~/.config/keel-core/keel-core.md"]}\n' "$PROVIDER" > "$HOME/.config/opencode/opencode.json"
mock; (cd "$HOME/work" && timeout 90 opencode run "say hi" >/dev/null 2>&1); unmock
check "control: with only the hub listed, the core arrives" test "$(sent "$CORE")" -ge 1
check "control: ...and the persona does not (OpenCode follows no includes)" test "$(sent "$PERSONA")" = 0

sc "Claude Code $(claude --version 2>/dev/null)"
reset; mkdir -p "$HOME/.claude"; printf 'OPERATOR_TEXT_55d1\n' > "$HOME/.claude/CLAUDE.md"
keel install --root "$ROOT" >/dev/null 2>&1; mark
mock
(cd "$HOME/work" && ANTHROPIC_BASE_URL=http://127.0.0.1:9999 ANTHROPIC_AUTH_TOKEN=fake CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1 DISABLE_AUTOUPDATER=1 timeout 120 claude -p "say hi" >/dev/null 2>&1)
unmock
check "the request reached the endpoint" test "$(sent '/v1/messages')" -ge 1
check "the core reaches the model (the import of the hub is followed)" test "$(sent "$CORE")" -ge 1
check "the persona reaches the model (the include inside the hub is followed)" test "$(sent "$PERSONA")" -ge 1
check "the ledger reaches the model" test "$(sent "$LEDGER")" -ge 1
check "the skill reaches the model (its description, from ~/.claude/skills)" test "$(sent "$SKILL")" -ge 1
check "the operator's own CLAUDE.md text still arrives" test "$(sent 'OPERATOR_TEXT_55d1')" -ge 1

sc "Codex $(codex --version 2>/dev/null | tail -1)"
# Codex speaks only the Responses protocol; the fake endpoint answers it.
reset; mkdir -p "$HOME/.codex"
printf '%s\n' 'model = "m"' 'model_provider = "mock"' '[model_providers.mock]' 'name = "mock"' 'base_url = "http://127.0.0.1:9999/v1"' 'env_key = "MOCK_KEY"' 'wire_api = "responses"' > "$HOME/.codex/config.toml"
printf 'OPERATOR_TEXT_55d1\n' > "$HOME/.codex/AGENTS.md"
keel install --root "$ROOT" >/dev/null 2>&1; mark; keel install --root "$ROOT" >/dev/null 2>&1   # the copy is refreshed to hold the marks
codexrun() { (cd "$HOME/work" && MOCK_KEY=x timeout 120 codex exec --skip-git-repo-check "say hi" >/dev/null 2>&1); }
mock; codexrun; unmock
check "the request reached the endpoint" test "$(sent '/v1/responses')" -ge 1
check "the core reaches the model (the block holds the hub)" test "$(sent "$CORE")" -ge 1
check "the persona reaches the model (inlined in the copy)" test "$(sent "$PERSONA")" -ge 1
check "the ledger reaches the model (inlined in the copy)" test "$(sent "$LEDGER")" -ge 1
check "the skill reaches the model (its description, from ~/.agents/skills)" test "$(sent "$SKILL")" -ge 1
check "the operator's own AGENTS.md text still arrives" test "$(sent 'OPERATOR_TEXT_55d1')" -ge 1
# The known limit of a copy: what the agent writes to a live file later does not
# reach this harness until the installer runs again.
LATER="MARKER_LATER_c0de"
printf '\n%s\n' "$LATER" >> "$HOME/.config/keel-core/live/FEEDBACK-LEDGER.md"
: > /tmp/mock.log; mock; codexrun; unmock
check "limit: a ledger line written after the install does not reach Codex" test "$(sent "$LATER")" = 0
keel sync >/dev/null 2>&1    # no --root: the installed system does not need the repository
: > /tmp/mock.log; mock; codexrun; unmock
check "...and does after keel sync refreshes the copy" test "$(sent "$LATER")" -ge 1

sc "Pi $(pi --version 2>/dev/null | tail -1)"
# A custom provider in models.json that speaks the chat-completions protocol.
reset; mkdir -p "$HOME/.pi/agent"
printf '%s' '{"providers":{"mock":{"baseUrl":"http://127.0.0.1:9999/v1","api":"openai-completions","apiKey":"x","models":[{"id":"m"}]}}}' > "$HOME/.pi/agent/models.json"
printf 'OPERATOR_TEXT_55d1\n' > "$HOME/.pi/agent/AGENTS.md"
keel install --root "$ROOT" >/dev/null 2>&1; mark; keel install --root "$ROOT" >/dev/null 2>&1
pirun() { (cd "$HOME/work" && timeout 120 pi -p "say hi" --provider mock --model m >/dev/null 2>&1); }
mock; pirun; unmock
check "the request reached the endpoint" test "$(sent '/v1/chat/completions')" -ge 1
check "the core reaches the model (the block holds the hub)" test "$(sent "$CORE")" -ge 1
check "the persona reaches the model (inlined in the copy)" test "$(sent "$PERSONA")" -ge 1
check "the ledger reaches the model (inlined in the copy)" test "$(sent "$LEDGER")" -ge 1
check "the skill reaches the model (its description, from ~/.agents/skills)" test "$(sent "$SKILL")" -ge 1
check "the operator's own AGENTS.md text still arrives" test "$(sent 'OPERATOR_TEXT_55d1')" -ge 1
printf '\n%s\n' "$LATER" >> "$HOME/.config/keel-core/live/FEEDBACK-LEDGER.md"
: > /tmp/mock.log; mock; pirun; unmock
check "limit: a ledger line written after the install does not reach Pi" test "$(sent "$LATER")" = 0
keel sync >/dev/null 2>&1
: > /tmp/mock.log; mock; pirun; unmock
check "...and does after keel sync refreshes the copy" test "$(sent "$LATER")" -ge 1

sc "Antigravity CLI $(agy --version 2>/dev/null | tail -1)"
# Gemini API key mode (its documentation): a provider in settings.json, the key
# in the environment, and a base URL variable for a Gemini-compatible endpoint.
agyrun() { (cd "$HOME/work" && GEMINI_API_KEY=x GOOGLE_GEMINI_BASE_URL=http://127.0.0.1:9999 timeout 120 agy -p "say hi" >/dev/null 2>&1); }
agyreset() { reset; mkdir -p "$HOME/.gemini/antigravity-cli" "$HOME/.gemini/config"; printf '{"modelProvider":"gemini"}' > "$HOME/.gemini/antigravity-cli/settings.json"; printf 'OPERATOR_TEXT_55d1\n' > "$HOME/.gemini/config/AGENTS.md"; }
agyreset
keel install --root "$ROOT" >/dev/null 2>&1; mark
mock; agyrun; unmock
check "the request reached the endpoint" test "$(sent ':streamGenerateContent')" -ge 1
check "the core reaches the model (the link to the hub is expanded)" test "$(sent "$CORE")" -ge 1
check "the persona reaches the model (linked by the installer)" test "$(sent "$PERSONA")" -ge 1
check "the ledger reaches the model (linked by the installer)" test "$(sent "$LEDGER")" -ge 1
check "the skill reaches the model (its description, from ~/.agents/skills)" test "$(sent "$SKILL")" -ge 1
check "the operator's own AGENTS.md text still arrives" test "$(sent 'OPERATOR_TEXT_55d1')" -ge 1
# Control: the defect found on 2026-12-07. With only the hub linked the persona
# must NOT arrive; if it does, Antigravity started following nested includes.
agyreset
keel install --root "$ROOT" >/dev/null 2>&1; mark
printf 'OPERATOR_TEXT_55d1\n\n@[keel-core](~/.config/keel-core/keel-core.md)\n' > "$HOME/.gemini/config/AGENTS.md"
: > /tmp/mock.log; mock; agyrun; unmock
check "control: with only the hub linked, the core arrives" test "$(sent "$CORE")" -ge 1
check "control: ...and the persona does not (nested includes are not followed)" test "$(sent "$PERSONA")" = 0

# The size limit, measured with the real program. Antigravity reads about 24,000
# bytes of rules after expanding the links and cuts the rest; the ledger grows at
# its end, so what is cut is the newest entries. doctor says so before it happens.
agyreset
keel install --root "$ROOT" >/dev/null 2>&1
L="$HOME/.config/keel-core/live/FEEDBACK-LEDGER.md"; : > "$L"
for i in $(seq 1 480); do printf 'LEDGERLINE-%05d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx\n' "$i" >> "$L"; done   # about 30 KB
: > /tmp/mock.log; mock; agyrun; unmock
check "limit: the first lines of a 30 KB ledger reach Antigravity" test "$(sent 'LEDGERLINE-00001')" -ge 1
check "limit: ...and the newest lines do not (it cuts at about 24,000 bytes)" test "$(sent 'LEDGERLINE-00480')" = 0
check "doctor warns about it with a size-limit finding" bash -c "keel doctor --root '$ROOT' | grep -q 'size-limit'"
check "...and for no other harness (none of them cut anything measured)" bash -c "[ \$(keel doctor --root '$ROOT' | grep -c 'size-limit') = 1 ]"

printf '\n%d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" = 0 ]
