#!/usr/bin/env bash
# Keel-core installer.
#
# Installs, for every harness it detects:
#   - the development rules, delivered by the dev-governance-kit installer (the
#     owner of the rules and of their managed blocks), fed with Keel-core's pinned copy
#   - the Context7 MCP server (remote)
#   - the Engram MCP server (local), installing the engram binary if it is missing
#
# The contract - targets, ownership, what it respects and what it never touches -
# is installer/README.md. This file implements that contract and nothing else.
#
# Usage:
#   bash installer/install.sh [--dry-run] [--uninstall] [--only h1,h2]

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RULES_FILE="$REPO_ROOT/skills/ai-governance/development-rules.md"
CONTEXT7_URL="https://mcp.context7.com/mcp"
ENGRAM_REPO="Gentleman-Programming/engram"
ALL_HARNESSES="claude codex opencode pi antigravity"

# The rules are delivered by the dev-governance-kit installer, pinned to one commit
# the same way the rules themselves are pinned: a change is a visible diff here.
KIT_REPO_URL="https://github.com/jcarlos-coder/xms-gobernanza-ai.git"
KIT_COMMIT="58deb64bdce799ef008a4a375376eb81315e2b81"
KIT_DIR="${KEEL_KIT_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/keel-core/dev-governance-kit}"

DRY_RUN=0
MODE=install
ONLY=""
STAMP="$(date +%Y%m%d-%H%M%S)"
STATE_DIR="${XDG_STATE_HOME:-$HOME/.local/state}/keel-core"
STATE_FILE="$STATE_DIR/installed"
FAILURES=0
ENGRAM_BIN=""
declare -A BACKED_UP=()

usage() {
  cat <<'EOF'
Keel-core installer

Usage: bash installer/install.sh [options]

  --dry-run        Show what would change; write nothing, run nothing
  --uninstall      Remove only what this installer added
  --only LIST      Comma-separated harnesses: claude,codex,opencode,pi,antigravity
  -h, --help       Show this help

Environment:
  CONTEXT7_API_KEY     Optional. Sent to Context7 for higher rate limits
  KEEL_KIT_DIR         Optional. Use this dev-governance-kit clone as it is,
                       instead of the pinned clone Keel-core manages
  CLAUDE_CONFIG_DIR    Honored (Claude Code CLI and desktop)
  CODEX_HOME           Honored (Codex)
  PI_CODING_AGENT_DIR  Honored (Pi)
  XDG_CONFIG_HOME      Honored (OpenCode)
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --dry-run) DRY_RUN=1 ;;
    --uninstall) MODE=uninstall ;;
    --only) ONLY="${2:-}"; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
  shift
done

command -v python3 >/dev/null 2>&1 || { echo "error: python3 is required" >&2; exit 1; }
[[ -f "$RULES_FILE" ]] || { echo "error: rules file not found: $RULES_FILE" >&2; exit 1; }

# --- output -----------------------------------------------------------------

report() { printf '  %-12s %-8s %-10s %s\n' "$1" "$2" "$3" "${4:-}"; }
fail() { report "$1" "$2" "failed" "$3"; FAILURES=$((FAILURES + 1)); }

# Run a command, or only describe it in a dry run.
run() {
  if [[ $DRY_RUN -eq 1 ]]; then
    return 0
  fi
  "$@" >/dev/null 2>&1
}

# --- state: what this installer added, so uninstall removes only that -------

record() {
  [[ $DRY_RUN -eq 1 ]] && return 0
  mkdir -p "$STATE_DIR"
  touch "$STATE_FILE"
  grep -qxF "$*" "$STATE_FILE" || printf '%s\n' "$*" >> "$STATE_FILE"
}

recorded() { [[ -f "$STATE_FILE" ]] && grep -qxF "$*" "$STATE_FILE"; }

unrecord() {
  [[ $DRY_RUN -eq 1 || ! -f "$STATE_FILE" ]] && return 0
  grep -vxF "$*" "$STATE_FILE" > "$STATE_FILE.tmp" || true
  mv "$STATE_FILE.tmp" "$STATE_FILE"
}

# Copy a file aside once per run, before its first change.
backup() {
  local file="$1"
  [[ $DRY_RUN -eq 1 || ! -f "$file" || -n "${BACKED_UP[$file]:-}" ]] && return 0
  cp -p "$file" "$file.keel-bak-$STAMP"
  BACKED_UP[$file]=1
}

# --- harness paths ----------------------------------------------------------

claude_dir() { printf '%s' "${CLAUDE_CONFIG_DIR:-$HOME/.claude}"; }
claude_json() {
  if [[ -n "${CLAUDE_CONFIG_DIR:-}" ]]; then printf '%s/.claude.json' "$CLAUDE_CONFIG_DIR"
  else printf '%s/.claude.json' "$HOME"; fi
}
codex_dir() { printf '%s' "${CODEX_HOME:-$HOME/.codex}"; }
opencode_dir() { printf '%s/opencode' "${XDG_CONFIG_HOME:-$HOME/.config}"; }
pi_dir() { printf '%s' "${PI_CODING_AGENT_DIR:-$HOME/.pi/agent}"; }
agy_dir() { printf '%s/.gemini/config' "$HOME"; }

rules_target() {
  case "$1" in
    claude) printf '%s/CLAUDE.md' "$(claude_dir)" ;;
    codex) printf '%s/AGENTS.md' "$(codex_dir)" ;;
    opencode) printf '%s/AGENTS.md' "$(opencode_dir)" ;;
    pi) printf '%s/AGENTS.md' "$(pi_dir)" ;;
    antigravity) printf '%s/AGENTS.md' "$(agy_dir)" ;;
  esac
}


mcp_file() {
  case "$1" in
    claude) claude_json ;;
    codex) printf '%s/config.toml' "$(codex_dir)" ;;
    opencode) printf '%s/opencode.json' "$(opencode_dir)" ;;
    pi) printf '%s/mcp.json' "$(pi_dir)" ;;
    antigravity) printf '%s/mcp_config.json' "$(agy_dir)" ;;
  esac
}

harness_cli() {
  case "$1" in
    claude) printf claude ;; codex) printf codex ;; opencode) printf opencode ;;
    pi) printf pi ;; antigravity) printf agy ;;
  esac
}

harness_home() {
  case "$1" in
    claude) claude_dir ;; codex) codex_dir ;; opencode) opencode_dir ;;
    pi) pi_dir ;; antigravity) agy_dir ;;
  esac
}

has_cli() { command -v "$(harness_cli "$1")" >/dev/null 2>&1; }

detected() { has_cli "$1" || [[ -d "$(harness_home "$1")" ]]; }

selected() {
  [[ -z "$ONLY" ]] && return 0
  [[ ",$ONLY," == *",$1,"* ]]
}

# --- helpers in python: managed blocks and JSON configs ---------------------

PY_HELPER='
import json, os, re, sys

FB = "<!-- governance-kit:development-rules:begin -->"
FE = "<!-- governance-kit:development-rules:end -->"

def read(path):
    return open(path, encoding="utf-8").read() if os.path.exists(path) else ""

def span(text, begin, end):
    i = text.find(begin)
    if i < 0:
        return None
    j = text.find(end, i)
    return None if j < 0 else (i, j + len(end))

def load_json(path):
    text = read(path)
    if not text.strip():
        return {}
    if path.endswith(".jsonc"):
        text = re.sub(r"(?m)^\s*//.*$", "", text)
        text = re.sub(r",(\s*[}\]])", r"\1", text)
    return json.loads(text)

def save_json(path, data):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        json.dump(data, f, indent=2)
        f.write("\n")

def is_import_of(line, rules):
    line = line.strip()
    if not (line.startswith("@") and line.endswith("development-rules.md")):
        return None
    target = os.path.realpath(os.path.expanduser(line[1:]))
    return target == os.path.realpath(rules)

op, args = sys.argv[1], sys.argv[2:]

if op == "foreign-import":
    # yes when the file imports a development-rules.md other than the pinned one
    target, rules = args
    found = [is_import_of(l, rules) for l in read(target).splitlines()]
    print("yes" if False in found else "no")

elif op == "rules-remove":
    # remove the managed block, or the import line of the pinned rules
    target, rules = args
    text = read(target)
    s = span(text, FB, FE)
    if s:
        before, after = text[:s[0]], text[s[1]:]
    else:
        lines = text.splitlines(keepends=True)
        keep = [l for l in lines if not is_import_of(l, rules)]
        if len(keep) == len(lines):
            print("absent")
            sys.exit()
        before, after = "".join(keep), ""
    if after.startswith("\n"):
        after = after[1:]
    while before.endswith("\n\n"):
        before = before[:-1]
    open(target, "w", encoding="utf-8").write(before + after)
    print("removed")

elif op == "delivery-config":
    # the kit reads YAML, and JSON is YAML: one target per harness
    out, rules, never_touch, *pairs = args
    targets = {}
    for pair in pairs:
        harness, path = pair.split("=", 1)
        target = {"strategy": "native-import" if harness == "claude" else "generated-block",
                  "file": path, "kits": ["development-rules"]}
        if harness == "codex":
            target["never_touch"] = never_touch
        targets[harness] = target
    config = {"kits": {"development-rules": {"source": rules}}, "targets": targets}
    open(out, "w", encoding="utf-8").write(json.dumps(config, indent=2) + "\n")

elif op == "json-has":
    path, name = args
    print("yes" if name in (load_json(path).get("mcpServers") or {}) else "no")

elif op == "opencode-has":
    name, files = args[0], args[1:]
    found = "none"
    for path in files:
        if not os.path.exists(path):
            continue
        mcp = load_json(path).get("mcp") or {}
        if name in (mcp.get("servers") or {}):
            print("v2")
            sys.exit()
        if isinstance(mcp.get(name), dict):
            found = "v1"
    print(found)

elif op == "opencode-remove":
    path, name = args
    data = load_json(path)
    servers = (data.get("mcp") or {}).get("servers") or {}
    if name in servers:
        del servers[name]
        save_json(path, data)
        print("removed")
    else:
        print("absent")

elif op == "agy-add":
    path, name, spec = args
    data = load_json(path)
    data.setdefault("mcpServers", {})[name] = json.loads(spec)
    save_json(path, data)

elif op == "agy-remove":
    path, name = args
    data = load_json(path)
    if name in (data.get("mcpServers") or {}):
        del data["mcpServers"][name]
        save_json(path, data)
        print("removed")
    else:
        print("absent")
'

py() { python3 -c "$PY_HELPER" "$@"; }

# --- engram binary ----------------------------------------------------------

ensure_engram() {
  if command -v engram >/dev/null 2>&1; then
    ENGRAM_BIN="$(command -v engram)"
    report engram binary present "$ENGRAM_BIN"
    return 0
  fi

  if command -v brew >/dev/null 2>&1; then
    if [[ $DRY_RUN -eq 1 ]]; then
      report engram binary would-add "brew install gentleman-programming/tap/engram"
      ENGRAM_BIN="engram"
      return 0
    fi
    if brew install gentleman-programming/tap/engram >/dev/null 2>&1; then
      ENGRAM_BIN="$(command -v engram)"
      report engram binary added "via brew: $ENGRAM_BIN"
      return 0
    fi
    fail engram binary "brew install failed"
    return 1
  fi

  local os arch target_dir="$HOME/.local/bin"
  case "$(uname -s)" in
    Linux) os=linux ;; Darwin) os=darwin ;;
    *) fail engram binary "unsupported OS $(uname -s)"; return 1 ;;
  esac
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;; aarch64|arm64) arch=arm64 ;;
    *) fail engram binary "unsupported architecture $(uname -m)"; return 1 ;;
  esac

  if [[ $DRY_RUN -eq 1 ]]; then
    report engram binary would-add "latest release, ${os}_${arch}, checksum-verified, into $target_dir"
    ENGRAM_BIN="$target_dir/engram"
    return 0
  fi

  command -v curl >/dev/null 2>&1 || { fail engram binary "curl is required to download it"; return 1; }
  local tag ver asset tmp base
  tag="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$ENGRAM_REPO/releases/latest")"
  tag="${tag##*/}"
  ver="${tag#v}"
  asset="engram_${ver}_${os}_${arch}.tar.gz"
  base="https://github.com/$ENGRAM_REPO/releases/download/$tag"
  tmp="$(mktemp -d)"
  if ! curl -fsSL -o "$tmp/$asset" "$base/$asset" || ! curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt"; then
    rm -rf "$tmp"; fail engram binary "download of $asset failed"; return 1
  fi
  local verify=(sha256sum -c -)
  command -v sha256sum >/dev/null 2>&1 || verify=(shasum -a 256 -c -)
  if ! (cd "$tmp" && grep "  $asset\$" checksums.txt | "${verify[@]}" >/dev/null 2>&1); then
    rm -rf "$tmp"; fail engram binary "checksum mismatch for $asset: nothing installed"; return 1
  fi
  tar -xzf "$tmp/$asset" -C "$tmp" engram
  mkdir -p "$target_dir"
  install -m 0755 "$tmp/engram" "$target_dir/engram"
  rm -rf "$tmp"
  ENGRAM_BIN="$target_dir/engram"
  record engram binary "$ENGRAM_BIN"
  report engram binary added "$tag into $ENGRAM_BIN"
  case ":$PATH:" in *":$target_dir:"*) ;; *) report engram binary note "$target_dir is not on PATH; add it to your shell profile" ;; esac
}

# --- rules: delivered by the dev-governance-kit installer --------------------

kit_ready() {
  # Make the pinned kit available. Returns non-zero when it cannot run now.
  local missing=""
  for tool in node npm; do command -v "$tool" >/dev/null 2>&1 || missing+=" $tool"; done
  if [[ -n "$missing" ]]; then
    fail rules kit "the dev-governance-kit installer needs:$missing"
    return 1
  fi

  if [[ -n "${KEEL_KIT_DIR:-}" ]]; then
    [[ -f "$KIT_DIR/installer/bin.js" ]] || { fail rules kit "no installer/bin.js in KEEL_KIT_DIR=$KIT_DIR"; return 1; }
  elif [[ "$(git -C "$KIT_DIR" rev-parse HEAD 2>/dev/null || true)" != "$KIT_COMMIT" ]]; then
    if [[ $DRY_RUN -eq 1 ]]; then
      report rules kit would-add "clone $KIT_REPO_URL at ${KIT_COMMIT:0:7} into $KIT_DIR"
      return 1
    fi
    command -v git >/dev/null 2>&1 || { fail rules kit "git is required to fetch the kit"; return 1; }
    if [[ ! -d "$KIT_DIR/.git" ]]; then
      mkdir -p "$(dirname "$KIT_DIR")"
      git clone -q --no-checkout "$KIT_REPO_URL" "$KIT_DIR" >/dev/null 2>&1 \
        || { fail rules kit "cannot clone $KIT_REPO_URL"; return 1; }
    fi
    if ! git -C "$KIT_DIR" fetch -q origin "$KIT_COMMIT" >/dev/null 2>&1 \
      || ! git -C "$KIT_DIR" checkout -q --detach "$KIT_COMMIT" >/dev/null 2>&1; then
      fail rules kit "commit ${KIT_COMMIT:0:7} is not published on $KIT_REPO_URL"
      return 1
    fi
    report rules kit added "$KIT_DIR at ${KIT_COMMIT:0:7}"
  fi

  if [[ ! -d "$KIT_DIR/installer/node_modules" ]]; then
    if [[ $DRY_RUN -eq 1 ]]; then
      report rules kit would-add "npm ci in $KIT_DIR/installer"
      return 1
    fi
    (cd "$KIT_DIR/installer" && npm ci --no-audit --no-fund >/dev/null 2>&1) \
      || { fail rules kit "npm ci failed in $KIT_DIR/installer"; return 1; }
  fi
}

kit() { node "$KIT_DIR/installer/bin.js" "$@"; }

deliver_rules() {
  local pairs=() h target
  for h in "$@"; do
    target="$(rules_target "$h")"
    if [[ "$h" == claude && "$(py foreign-import "$target" "$RULES_FILE")" == yes ]]; then
      report "$h" rules respected "$target already imports another development-rules.md"
      continue
    fi
    pairs+=("$h=$target")
  done
  [[ ${#pairs[@]} -eq 0 ]] && return 0
  kit_ready || return 0

  local config
  config="$(mktemp "${TMPDIR:-/tmp}/keel-delivery.XXXXXX")"
  py delivery-config "$config" "$RULES_FILE" "$(codex_dir)/AGENTS.override.md" "${pairs[@]}"

  if [[ $DRY_RUN -eq 0 ]]; then
    # The kit treats a missing directory as a harness that is not installed.
    for pair in "${pairs[@]}"; do mkdir -p "$(dirname "${pair#*=}")"; done
  fi

  local line status
  declare -A state=()
  while IFS= read -r line; do
    [[ "$line" =~ ([a-z]+)\ /\ development-rules\ —\ ([a-z-]+) ]] || continue
    state[${BASH_REMATCH[1]}]="${BASH_REMATCH[2]}"
  done < <(kit --status --config="$config" 2>&1 || true)

  for pair in "${pairs[@]}"; do
    h="${pair%%=*}"; target="${pair#*=}"; status="${state[$h]:-unknown}"
    case "$status" in
      wired) report "$h" rules present "$target" ;;
      not-wired|drifted)
        if [[ $DRY_RUN -eq 1 ]]; then
          report "$h" rules would-add "$target ($status)"
        else
          backup "$target"
        fi ;;
      harness-not-installed)
        # Only reachable in a dry run: a real run creates the directory first.
        if [[ $DRY_RUN -eq 1 ]]; then report "$h" rules would-add "$target"
        else fail "$h" rules "the kit reported '$status' for $target"; fi ;;
      *) fail "$h" rules "the kit reported '$status' for $target" ;;
    esac
  done

  if [[ $DRY_RUN -eq 0 ]]; then
    local applied
    applied="$(kit --apply --yes --config="$config" 2>&1)" || fail rules kit "the kit failed: ${applied##*$'\n'}"
    for pair in "${pairs[@]}"; do
      h="${pair%%=*}"; target="${pair#*=}"; status="${state[$h]:-unknown}"
      [[ "$status" == not-wired || "$status" == drifted ]] || continue
      if grep -qF "applied: $h / development-rules" <<<"$applied"; then
        # Only a block this run created is Keel-core's to remove later.
        [[ "$status" == not-wired ]] && record "$h" rules
        report "$h" rules "$([[ $status == not-wired ]] && echo added || echo updated)" "$target"
      else
        fail "$h" rules "the kit did not apply $target"
      fi
    done
  fi
  rm -f "$config"
}

uninstall_rules() {
  local h="$1" target
  target="$(rules_target "$h")"
  if ! recorded "$h" rules; then
    report "$h" rules kept "not added by this installer"
    return 0
  fi
  if [[ $DRY_RUN -eq 1 ]]; then report "$h" rules would-rm "$target"; return 0; fi
  backup "$target"
  py rules-remove "$target" "$RULES_FILE" >/dev/null
  unrecord "$h" rules
  report "$h" rules removed "$target"
}

# --- MCP servers ------------------------------------------------------------

# present | absent | v1 (OpenCode only: a legacy entry that OpenCode 2 does not read)
mcp_state() {
  local h="$1" name="$2" file
  file="$(mcp_file "$h")"
  case "$h" in
    claude|pi|antigravity) [[ "$(py json-has "$file" "$name")" == yes ]] && echo present || echo absent ;;
    codex) [[ -f "$file" ]] && grep -q "^\[mcp_servers\.$name\]" "$file" && echo present || echo absent ;;
    opencode)
      case "$(py opencode-has "$name" "$(opencode_dir)/opencode.json" "$(opencode_dir)/opencode.jsonc")" in
        v2) echo present ;; v1) echo v1 ;; *) echo absent ;;
      esac ;;
  esac
}

context7_add() {
  local h="$1" key="${CONTEXT7_API_KEY:-}"
  case "$h" in
    claude)
      local args=(claude mcp add --scope user --transport http)
      [[ -n "$key" ]] && args+=(--header "Authorization: Bearer $key")
      run "${args[@]}" context7 "$CONTEXT7_URL" ;;
    codex)
      run codex mcp add context7 --url "$CONTEXT7_URL" ;;
    opencode)
      local args=(opencode mcp add --global --url "$CONTEXT7_URL")
      [[ -n "$key" ]] && args+=(--header "Authorization=Bearer $key")
      run "${args[@]}" context7 ;;
    pi)
      local args=(pi mcp add context7 --url "$CONTEXT7_URL")
      [[ -n "$key" ]] && args+=(--bearer-token-env-var CONTEXT7_API_KEY)
      run "${args[@]}" ;;
    antigravity)
      local spec
      spec="$(python3 -c 'import json,sys; s={"serverUrl": sys.argv[1]}; k=sys.argv[2]
if k: s["headers"]={"Authorization": "Bearer "+k}
print(json.dumps(s))' "$CONTEXT7_URL" "$key")"
      run py agy-add "$(mcp_file antigravity)" context7 "$spec" ;;
  esac
}

engram_add() {
  local h="$1"
  case "$h" in
    claude) run claude mcp add --scope user engram -- "$ENGRAM_BIN" mcp --tools=agent ;;
    codex) run codex mcp add engram -- "$ENGRAM_BIN" mcp --tools=agent ;;
    opencode) run opencode mcp add --global engram -- "$ENGRAM_BIN" mcp --tools=agent ;;
    pi) run pi mcp add engram -- "$ENGRAM_BIN" mcp --tools=agent ;;
    antigravity)
      local spec
      spec="$(python3 -c 'import json,sys; print(json.dumps({"command": sys.argv[1], "args": ["mcp", "--tools=agent"]}))' "$ENGRAM_BIN")"
      run py agy-add "$(mcp_file antigravity)" engram "$spec" ;;
  esac
}

mcp_remove() {
  local h="$1" name="$2"
  case "$h" in
    claude) run claude mcp remove --scope user "$name" ;;
    codex) run codex mcp remove "$name" ;;
    opencode) run py opencode-remove "$(mcp_file opencode)" "$name" ;;
    pi) run pi mcp remove "$name" ;;
    antigravity) run py agy-remove "$(mcp_file antigravity)" "$name" ;;
  esac
}

install_mcp() {
  local h="$1" name="$2" state
  state="$(mcp_state "$h" "$name")"
  if [[ "$state" == present ]]; then
    report "$h" "$name" present "already configured: left as it is"
    return 0
  fi
  if [[ "$name" == engram && -z "$ENGRAM_BIN" ]]; then
    report "$h" "$name" skipped "engram binary unavailable"
    return 0
  fi
  if [[ "$h" != antigravity ]] && ! has_cli "$h"; then
    report "$h" "$name" skipped "$(harness_cli "$h") CLI not on PATH, which this harness needs to register MCP servers"
    return 0
  fi
  local note=""
  [[ "$state" == v1 ]] && note=" (a legacy V1 entry exists; OpenCode 2 reads only mcp.servers, so it is left alone and a V2 entry is added)"
  [[ "$h" == codex && "$name" == context7 && -n "${CONTEXT7_API_KEY:-}" ]] && \
    note=" (without the API key: set bearer_token_env_var = \"CONTEXT7_API_KEY\" under [mcp_servers.context7] in $(mcp_file codex) to send it)"
  if [[ $DRY_RUN -eq 1 ]]; then
    report "$h" "$name" would-add "$(mcp_file "$h")$note"
    return 0
  fi
  backup "$(mcp_file "$h")"
  local ok=0
  if [[ "$name" == context7 ]]; then context7_add "$h" || ok=1; else engram_add "$h" || ok=1; fi
  if [[ $ok -ne 0 || "$(mcp_state "$h" "$name")" != present ]]; then
    fail "$h" "$name" "registration did not take effect in $(mcp_file "$h")"
    return 0
  fi
  record "$h" mcp "$name"
  report "$h" "$name" added "$(mcp_file "$h")$note"
}

uninstall_mcp() {
  local h="$1" name="$2"
  if ! recorded "$h" mcp "$name"; then
    report "$h" "$name" kept "not added by this installer"
    return 0
  fi
  if [[ "$h" != antigravity && "$h" != opencode ]] && ! has_cli "$h"; then
    report "$h" "$name" skipped "$(harness_cli "$h") CLI not on PATH; remove it by hand from $(mcp_file "$h")"
    return 0
  fi
  if [[ $DRY_RUN -eq 1 ]]; then report "$h" "$name" would-rm "$(mcp_file "$h")"; return 0; fi
  backup "$(mcp_file "$h")"
  mcp_remove "$h" "$name" || true
  if [[ "$(mcp_state "$h" "$name")" == present ]]; then
    fail "$h" "$name" "still configured in $(mcp_file "$h")"
    return 0
  fi
  unrecord "$h" mcp "$name"
  report "$h" "$name" removed "$(mcp_file "$h")"
}

uninstall_engram() {
  local line path
  line="$(grep '^engram binary ' "$STATE_FILE" 2>/dev/null | head -1 || true)"
  if [[ -z "$line" ]]; then
    report engram binary kept "not installed by this installer"
    return 0
  fi
  path="${line#engram binary }"
  if [[ $DRY_RUN -eq 1 ]]; then report engram binary would-rm "$path"; return 0; fi
  rm -f "$path"
  unrecord "$line"
  report engram binary removed "$path"
}

# --- main -------------------------------------------------------------------

harnesses=()
for h in $ALL_HARNESSES; do
  selected "$h" && detected "$h" && harnesses+=("$h")
done

echo "Keel-core installer ($MODE$([[ $DRY_RUN -eq 1 ]] && echo ', dry run'))"
echo "  rules: $RULES_FILE"
if [[ ${#harnesses[@]} -eq 0 ]]; then
  echo "No supported harness detected. Supported: $ALL_HARNESSES"
  exit 0
fi
echo "  harnesses: ${harnesses[*]}"
echo

if [[ $MODE == install ]]; then
  ensure_engram || true
  deliver_rules "${harnesses[@]}"
  for h in "${harnesses[@]}"; do
    install_mcp "$h" context7
    install_mcp "$h" engram
  done
else
  for h in "${harnesses[@]}"; do
    uninstall_rules "$h"
    uninstall_mcp "$h" context7
    uninstall_mcp "$h" engram
  done
  uninstall_engram
fi

echo
if [[ ${#BACKED_UP[@]} -gt 0 ]]; then
  echo "Backups (suffix .keel-bak-$STAMP):"
  for f in "${!BACKED_UP[@]}"; do echo "  $f"; done
fi
if [[ $FAILURES -gt 0 ]]; then
  echo "$FAILURES step(s) failed. Nothing else was rolled back; see the lines marked failed."
  exit 1
fi
echo "Done. Restart each harness to load the changes."
