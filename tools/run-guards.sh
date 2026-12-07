#!/usr/bin/env bash
# The canonical command for the guard suite, and the only place it is written.
#
# The documentation and the CI both point here on purpose. A command that
# has to be repeated in three places has no owner, and an owner is what
# keeps the documentation, the CI and the developer from drifting apart:
# every one of them runs this script, so there is only one command to be
# right.
#
# Usage:
#   bash tools/run-guards.sh
#
# It runs from the repository root whatever the current directory is. It runs
# the Go tests first (the installer), then the Python guards, which resolve the
# interpreter and the locked dependencies through `uv`. Either failing fails
# the command; a missing Go is an error, never a silent skip.

set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

command -v go >/dev/null 2>&1 || {
  echo "tools/run-guards.sh: Go is required to test the installer (see go.mod)" >&2
  exit 1
}
go test ./... -count=1

exec uv run python -m unittest discover -s tests -v
