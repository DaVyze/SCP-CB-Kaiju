#!/usr/bin/env bash
# Wandelt alle Räume und Zusatzteile aus tools/rooms.json und tools/intro.json samt Umgebungstönen um.
# Aufruf: tools/convert_rooms.sh /pfad/zu/scpcb (braucht ffmpeg und ImageMagick)
set -euo pipefail
src=$(realpath "${1:?Pfad zum Original fehlt}")
cd "$(dirname "$0")/.."
source tools/env.sh
conv=$(mktemp); trap 'rm -f "$conv"' EXIT
(cd src && go build -o "$conv" ./cmd/roomconv)
# Das Blatt von SCP-012 nennt eine Textur, die es im Original nicht gibt.
ffmpeg -nostdin -v error -y -i "$src/GFX/map/scp-012_0.jpg" -map_metadata -1 -bitexact Imports/replacements/scp-012_diffuse.png
python3 -I - $(cd "$src/GFX/map" && ls -- *.b3d *.x forest/*.b3d) <<'P' | while read -r kind name rest; do
import json, sys
rooms = [r for plan in ("rooms", "intro") for r in json.load(open(f"tools/{plan}.json"))["rooms"]]
for model in sorted({r["model"] for r in rooms}):
    print("room", model)
files = {f.lower().replace("/", "_"): f for f in sys.argv[1:]}
parts = {"cambase.x", "camhead.b3d", "leverbase.x", "leverhandle.x", "heavydoor1.x", "heavydoor2.x", "monitor.b3d"} # für Kameras, Hebel, Türen
extras = [x for r in rooms for x in r.get("extras", []) if x["model"].startswith("part_")]
file = lambda x: files.get(x["model"][5:] + ".b3d", x["model"][5:] + ".x")
parts |= {file(x) for x in extras}
solid = {file(x) for x in extras if x.get("solid")}
if parts:
    print("models", ",".join(sorted(parts)), "-solid", ",".join(sorted(solid)))
P
  "$conv" -src "$src" "-$kind" "$name" $rest -out Imports -replace Imports/replacements
done
python3 -I tools/make_screens.py "$src/GFX" Imports
convert() { ffmpeg -nostdin -v error -y -i "$src/SFX/Ambient/Room ambience/$1.ogg" -map_metadata -1 -bitexact -ac 1 -ar 48000 -c:a pcm_s16le "Imports/sounds/$2.wav"; }
convert lowdrone lowdrone
convert drip drip
convert rumble rumble
convert pulsing pulsing
convert 895 895
convert fuelpump fuelpump
convert FanOn FanOn
convert FanOff FanOff
convert Fan FanLoop
