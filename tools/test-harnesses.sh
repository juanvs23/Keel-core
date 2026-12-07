#!/usr/bin/env bash
# Run the installer and then the real agent harness CLIs, in a container with no
# network, and check what each one loaded. Needs Docker; the first build
# downloads the CLIs, later runs use the cache.
#
# Usage:
#   bash tools/test-harnesses.sh

set -euo pipefail
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"
command -v docker >/dev/null 2>&1 || { echo "tools/test-harnesses.sh: Docker is required" >&2; exit 1; }
docker build -q -t keel-clean-env:local -f tools/docker/Dockerfile . >/dev/null
docker build -q -t keel-harness-env:local -f tools/docker/Dockerfile.harnesses . >/dev/null
exec docker run --rm --network none keel-harness-env:local
