#!/usr/bin/env bash
# Erzeugt die Stage "Main" neu. Zusätzliche Argumente gehen an kaiju,
# zum Beispiel: SAVE=false tools/build_stage.sh --out /tmp/raum.png
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
save=${SAVE:-true}
args=()
[ "$save" = true ] && args+=(--allow-save)
# Als Argument wäre der Bauplan zu lang, daher steht er in einer eigenen Datei vor dem Skript.
script=$(mktemp --suffix=.lua); trap 'rm -f "$script"' EXIT
python3 -I - "$save" <<'P' > "$script"
import json, os, sys
plan = json.load(open("tools/rooms.json"))
for room in plan["rooms"]:
    room["data"] = json.load(open(f"Imports/{room['model']}.json"))
    room["metal"] = os.path.exists(f"Imports/{room['model']}_col_metal.glb")
def lua(v):
    if isinstance(v, dict):
        return "{" + ",".join(f"[{json.dumps(k)}]={lua(x)}" for k, x in v.items() if x is not None) + "}"
    if isinstance(v, list):
        return "{" + ",".join(map(lua, v)) + "}"
    return json.dumps(v, ensure_ascii=False)
print("local PLAN =", lua(plan | {"save": sys.argv[1] == "true"}))
print(open("tools/build_stage.lua").read())
P
kaiju run "$script" --project . --stage Main "${args[@]}" "$@"
if [ "$save" = true ]; then
  kaiju run tools/light_stage.lua --project . --stage Main --params "{\"sky\":${SKY:-0.08},\"save\":true}" --allow-save
  tools/build_hud.sh
  tools/build_menu.sh
fi
