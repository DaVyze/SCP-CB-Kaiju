#!/usr/bin/env bash
# Erzeugt die Stage "Main" neu. Zusätzliche Argumente gehen an kaiju,
# zum Beispiel: SAVE=false tools/build_stage.sh --out /tmp/raum.png
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
save=${SAVE:-true}
args=()
[ "$save" = true ] && args+=(--allow-save)
params=$(python3 -I - "$save" "${SKY:-0.08}" <<'P'
import json, sys
plan = json.load(open("tools/rooms.json"))
for room in plan["rooms"]:
    room["data"] = json.load(open(f"Imports/{room['model']}.json"))
print(json.dumps(plan | {"save": sys.argv[1] == "true", "sky": float(sys.argv[2])}))
P
)
kaiju run tools/build_stage.lua --project . --stage Main --params "$params" "${args[@]}" "$@"
if [ "$save" = true ]; then
  kaiju run tools/light_stage.lua --project . --stage Main --params "$params" --allow-save
  tools/build_hud.sh
  tools/build_menu.sh
fi
