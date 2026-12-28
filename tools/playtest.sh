#!/usr/bin/env bash
# Startet das Spiel mit Testtreiber und führt tools/playtest.lua aus.
# Optional: tools/playtest.sh andere_pruefung.lua [--out bild.png]
# Startet in der Stage Main, mit STAGE=Start im Startmenü.
# OPTIONS='{"rayTracingLevel":2}' gibt gespeicherte Optionen vor. Die Einleitung ist
# abgeschaltet, außer mit '{"intro":true}'.
# GAME_ARGS=-renderthread zeichnet wie unter Windows in einem eigenen Thread.
# PLAYTEST_START="x y z yaw" beginnt an einer anderen Stelle der Karte, ohne Angabe
# unten im Vorraum. PLAYTEST_START= (leer) nimmt den Start des Spiels.
# Läuft unsichtbar und stumm (tools/headless.sh), mit VISIBLE=1 im Fenster.
set -euo pipefail
cd "$(dirname "$0")/.."
if [ -z "${VISIBLE:-}${KAIJU_HEADLESS:-}" ]; then exec tools/headless.sh tools/playtest.sh "$@"; fi
source tools/env.sh
script=${1:-tools/playtest.lua}; shift || true
tmp=$(mktemp -d); pid=
trap '[ -n "$pid" ] && kill "$pid" 2>/dev/null; rm -rf "$tmp"' EXIT
overlay=$(cd src && ../tools/engine_fix.sh)
(cd src && go build -overlay "$overlay" -tags debug,soloud_openal,ai_driver -o "$tmp/game" .)
export PLAYTEST_START=${PLAYTEST_START-0.03 0.3 -0.02 0}
export XDG_DATA_HOME="$tmp" XDG_CONFIG_HOME="$tmp" # eigene Optionen des Spielers schonen
export AI_DRIVER_PORT=${PORT:-7791} AI_DRIVER_PAUSED=1 AI_DRIVER_SCRIPTED_INPUT=1 AI_DRIVER_FIXED_HZ=${HZ:-60}
KAIJU_MCP_TOKEN=$(head -c 24 /dev/urandom | base64 | tr -d '+/='); export KAIJU_MCP_TOKEN
mkdir -p "$tmp/KaijuEngine/scpcb"
python3 -I -c 'import json,sys; print(json.dumps({"intro": False} | json.loads(sys.argv[1] or "{}")))' "${OPTIONS:-}" > "$tmp/KaijuEngine/scpcb/options.json"
stage=$(python3 -I -c "import json,sys; print(json.load(open('Content/' + sys.argv[1] + '.stage'))['Id'])" "${STAGE:-Main}")
"$tmp/game" ${GAME_ARGS:-} -startStage "$stage" >"$tmp/game.log" 2>&1 & pid=$!
for _ in $(seq 50); do
  grep -q 'Game MCP listening' "$tmp/game.log" && break
  sleep 0.2
done
timeout 50 kaiju test "$script" --attach --port "$AI_DRIVER_PORT" "$@" || { rc=$?; grep -E 'WARN|ERROR|panic' "$tmp/game.log" | head -20 >&2; sed -n '/^panic/,$p' "$tmp/game.log" | head -40 >&2; exit $rc; }
grep -E '"level":"(WARN|ERROR)"' "$tmp/game.log" | head -20 >&2 || true
