#!/usr/bin/env bash
# Run the installer end to end on a clean Linux, in a container with no network.
# Needs Docker. The image is built from the current checkout every time.
#
# Usage:
#   bash tools/test-clean-env.sh
#
# Exit status is the scenario's: 0 when every check passes.

set -euo pipefail
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"
command -v docker >/dev/null 2>&1 || { echo "tools/test-clean-env.sh: Docker is required" >&2; exit 1; }
tag="keel-clean-env:local"
docker build -q -t "$tag" -f tools/docker/Dockerfile . >/dev/null
exec docker run --rm --network none "$tag"
