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
# It runs from the repository root whatever the current directory is, and it
# resolves the interpreter and the locked dependencies through `uv`.

set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

exec uv run python -m unittest discover -s tests -v
