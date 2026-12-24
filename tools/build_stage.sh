#!/usr/bin/env bash
# Erzeugt die Stage "Main" neu. Zusätzliche Argumente gehen an kaiju,
# zum Beispiel: SAVE=false tools/build_stage.sh --out /tmp/raum.png
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
save=${SAVE:-true}
args=()
[ "$save" = true ] && args+=(--allow-save)
params=$(python3 -I - "$save" "${LIGHT:-8}" "${SKY:-0.03}" "${FOG:-0.12}" <<'P'
import json, sys
room = "173_opt"
print(json.dumps({
    "room": room, "save": sys.argv[1] == "true", "light": float(sys.argv[2]), "sky": float(sys.argv[3]), "fog": float(sys.argv[4]),
    "data": json.load(open(f"Imports/{room}.json")),
    "doors": json.load(open(f"tools/{room}_doors.json")),
}))
P
)
kaiju run tools/build_stage.lua --project . --params "$params" "${args[@]}" "$@"
if [ "$save" = true ]; then
  kaiju run tools/light_stage.lua --project . --stage Main --params "$params" --allow-save
  tools/build_menu.sh
fi
