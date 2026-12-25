#!/usr/bin/env bash
# Wandelt alle Räume und Zusatzteile aus tools/rooms.json samt Umgebungstönen um.
# Aufruf: tools/convert_rooms.sh /pfad/zu/scpcb (braucht ffmpeg)
set -euo pipefail
src=$(realpath "${1:?Pfad zum Original fehlt}")
cd "$(dirname "$0")/.."
source tools/env.sh
conv=$(mktemp); trap 'rm -f "$conv"' EXIT
(cd src && go build -o "$conv" ./cmd/roomconv)
python3 -I - <<'P' | while read -r kind name; do
import json
plan = json.load(open("tools/rooms.json"))
for model in sorted({r["model"] for r in plan["rooms"]}):
    print("room", model)
parts = {x["model"][5:] + ".b3d" for r in plan["rooms"] for x in r.get("extras", []) if x["model"].startswith("part_")}
if parts:
    print("models", ",".join(sorted(parts)))
P
  "$conv" -src "$src" "-$kind" "$name" -out Imports -replace Imports/replacements
done
convert() { ffmpeg -nostdin -v error -y -i "$src/SFX/Ambient/Room ambience/$1.ogg" -map_metadata -1 -bitexact -ac 1 -ar 48000 -c:a pcm_s16le "Imports/sounds/$2.wav"; }
convert lowdrone lowdrone
convert drip drip
convert FanOn FanOn
convert FanOff FanOff
convert Fan FanLoop
