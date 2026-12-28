#!/usr/bin/env bash
# Erzeugt die Stage "Main" neu, mit PLAN=intro die Stage "Intro". Zusätzliche Argumente gehen an kaiju,
# zum Beispiel: SAVE=false tools/build_stage.sh --out /tmp/raum.png
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
save=${SAVE:-true}
plan=${PLAN:-rooms} name=Main
[ "$plan" = intro ] && name=Intro
python3 -I tools/new_stage.py "$name"
args=()
[ "$save" = true ] && args+=(--allow-save)
# Als Argument wäre der Bauplan zu lang, daher steht er in einer eigenen Datei vor dem Skript.
script=$(mktemp --suffix=.lua) old=$(mktemp)
# Das Skript beginnt mit einer leeren Stage: Die alte erst in Lua zu löschen
# sprengt bei dieser Größe Kaijus Grenze von 64 MB. Geht etwas schief, kommt
# die alte zurück.
stage=Content/$name.stage
cp "$stage" "$old"
trap 'rm -f "$script"; if [ -e "$old" ]; then cp "$old" "$stage"; rm -f "$old"; fi' EXIT
python3 -I - "$stage" <<'P'
import json, sys
id = json.load(open(sys.argv[1]))["Id"]
json.dump({"Id": id, "Entities": []}, open(sys.argv[1], "w"))
P
python3 -I - "$save" "$plan" <<'P' > "$script"
import json, os, sys
plan = json.load(open(f"tools/{sys.argv[2]}.json"))
spaces = json.load(open("tools/spaces.json")) # tools/room_space.py
for room in plan["rooms"]:
    room["data"] = json.load(open(f"Imports/{room['model']}.json"))
    room["space"] = " ".join(str(n) for box in spaces.get(room["model"], []) for n in box)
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
kaiju run "$script" --project . --stage "$name" "${args[@]}" "$@"
if [ "$save" = true ]; then
  rm -f "$old"
  kaiju run tools/light_stage.lua --project . --stage "$name" --params "{\"sky\":${SKY:-16},\"stage\":\"$name\",\"save\":true}" --allow-save
  tools/build_hud.sh "$name"
  tools/build_menu.sh
fi
