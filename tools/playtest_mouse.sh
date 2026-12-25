#!/usr/bin/env bash
# Prüft den Mausblick mit echten Mausereignissen unter XWayland, in einer
# eigenen unsichtbaren KWin-Sitzung. Braucht kwin_wayland und dbus-run-session.
# Optional: tools/playtest_mouse.sh fertiges_testspiel
# SPEED=2 prüft mit doppelter Mausempfindlichkeit aus den Optionen.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
game=${1:-$tmp/game}
[ $# -gt 0 ] || (cd src && go build -tags debug,soloud_openal,ai_driver -o "$game" .)
mkdir -m700 "$tmp/run"
export ALSOFT_DRIVERS=null XDG_RUNTIME_DIR="$tmp/run" XDG_CONFIG_HOME="$tmp" XDG_DATA_HOME="$tmp" AI_DRIVER_PORT=${PORT:-7794}
KAIJU_MCP_TOKEN=$(head -c 24 /dev/urandom | base64 | tr -d '+/='); export KAIJU_MCP_TOKEN
export SPEED=${SPEED:-1}
mkdir -p "$tmp/KaijuEngine/scpcb"; echo "{\"mouse\":$SPEED}" > "$tmp/KaijuEngine/scpcb/options.json"
unset WAYLAND_DISPLAY DISPLAY XAUTHORITY DBUS_SESSION_BUS_ADDRESS
stage=$(python3 -I -c "import json; print(json.load(open('Content/Main.stage'))['Id'])")
cat > "$tmp/session.sh" <<S
"$game" -startStage $stage > "$tmp/game.log" 2>&1 & pid=\$!
for _ in \$(seq 50); do grep -q 'Game MCP listening' "$tmp/game.log" && break; sleep 0.2; done
sleep 2
timeout 40 python3 -I tools/playtest_mouse.py > "$tmp/result" 2>&1
kill \$pid
S
KWIN_WAYLAND_NO_PERMISSION_CHECKS=1 timeout -k 3 65 dbus-run-session -- kwin_wayland --virtual --width 1600 --height 900 \
  --xwayland --no-lockscreen --no-global-shortcuts --socket wl-test --exit-with-session "bash $tmp/session.sh" > "$tmp/kwin.log" 2>&1 || true
cat "$tmp/result"
grep -q 'MAUS OK' "$tmp/result"
