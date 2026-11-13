#!/usr/bin/env bash
# Re-import the governance rule set from its upstream owner and re-pin it.
#
# Usage:
#   tools/sync-governance-rules.sh <path-to-dev-governance-kit>
#
# The upstream path is an argument on purpose: this repository must not carry
# a machine path, and the owner of the rules decides where upstream lives.
# The rule set is owned by the upstream `dev-governance-kit`; this script is
# the only sanctioned way to change the imported copy.
#
# What it does:
#   1. copies <upstream>/templates/development-rules.md over the imported copy
#   2. refuses the import if the result does not carry the sixteen rules
#   3. re-pins the import by rewriting the sha256 of the copy
#
# The pinned hash makes local drift detectable and makes a re-import visible
# in the diff: the owner decides when the import changes, and the change is
# recorded rather than happening silently.

set -euo pipefail

upstream="${1:-}"

if [[ -z "$upstream" ]]; then
  echo "usage: $0 <path-to-dev-governance-kit>" >&2
  exit 2
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source_file="$upstream/templates/development-rules.md"
target_rel="skills/ai-governance/development-rules.md"
pin_rel="skills/ai-governance/development-rules.sha256"

if [[ ! -f "$source_file" ]]; then
  echo "error: not found: $source_file" >&2
  echo "hint: the rule set lives at <upstream>/templates/development-rules.md" >&2
  exit 1
fi

before_hash=""
if [[ -f "$repo_root/$target_rel" ]]; then
  before_hash="$(sha256sum "$repo_root/$target_rel" | cut -d' ' -f1)"
fi

cp "$source_file" "$repo_root/$target_rel"

rule_count="$(grep -c '^[0-9]\+\. \*\*' "$repo_root/$target_rel" || true)"
if [[ "$rule_count" != "16" ]]; then
  echo "error: the imported rule set carries $rule_count numbered rules, expected 16" >&2
  echo "hint: the import was aborted; the previous copy is in the git history" >&2
  exit 1
fi

(
  cd "$repo_root"
  sha256sum "$target_rel" > "$pin_rel"
)

after_hash="$(sha256sum "$repo_root/$target_rel" | cut -d' ' -f1)"

echo "imported $target_rel"
echo "  rules:   $rule_count"
echo "  before:  ${before_hash:-none}"
echo "  after:   $after_hash"
if [[ "$before_hash" != "$after_hash" ]]; then
  echo "  the rule set changed: review the diff and commit the updated pin"
fi
