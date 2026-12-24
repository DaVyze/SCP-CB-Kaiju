#!/usr/bin/env bash
# Startet das Spiel mit Testtreiber und führt tools/playtest.lua aus.
# Optional: tools/playtest.sh andere_pruefung.lua [--out bild.png]
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
script=${1:-tools/playtest.lua}; shift || true
tmp=$(mktemp -d); pid=
trap '[ -n "$pid" ] && kill "$pid" 2>/dev/null; rm -rf "$tmp"' EXIT
(cd src && go build -tags debug,soloud_openal,ai_driver -o "$tmp/game" .)
export AI_DRIVER_PORT=${PORT:-7791} AI_DRIVER_PAUSED=1 AI_DRIVER_SCRIPTED_INPUT=1 AI_DRIVER_FIXED_HZ=60
KAIJU_MCP_TOKEN=$(head -c 24 /dev/urandom | base64 | tr -d '+/='); export KAIJU_MCP_TOKEN
"$tmp/game" >"$tmp/game.log" 2>&1 & pid=$!
for _ in $(seq 50); do
  grep -q 'Game MCP listening' "$tmp/game.log" && break
  sleep 0.2
done
timeout 50 kaiju test "$script" --attach --port "$AI_DRIVER_PORT" "$@" || { rc=$?; grep -E 'WARN|ERROR|panic' "$tmp/game.log" | head -20 >&2; exit $rc; }
grep -E '"level":"(WARN|ERROR)"' "$tmp/game.log" | head -20 >&2 || true
