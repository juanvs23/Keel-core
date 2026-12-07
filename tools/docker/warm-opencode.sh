#!/usr/bin/env bash
# Run OpenCode once against the fake endpoint so that its provider package is in
# the cache and a later run needs no network. Fails if it did not get that far.
set -eu
mkdir -p ~/.config/opencode ~/work
printf '%s' '{"provider":{"mock":{"npm":"@ai-sdk/openai-compatible","name":"mock","options":{"baseURL":"http://127.0.0.1:9999/v1","apiKey":"x"},"models":{"m":{"name":"m"}}}},"model":"mock/m"}' > ~/.config/opencode/opencode.json
MOCK_LOG=/tmp/warm.log node /opt/mock/mock.js & mock=$!
sleep 1
(cd ~/work && timeout 120 opencode run "warm up" >/dev/null 2>&1) || true
kill "$mock" 2>/dev/null || true
grep -q '/chat/completions' /tmp/warm.log || { echo "warm-up: OpenCode never reached the endpoint" >&2; exit 1; }
rm -rf ~/.config/opencode ~/work /tmp/warm.log
