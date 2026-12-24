#!/usr/bin/env bash
# Importiert den konvertierten Raum samt Texturen und Tönen und legt für jede Fläche ein
# beleuchtetes Material an. Vorhandenes in Content/ bleibt unverändert.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
room=173_opt
import() { # Quelle Ziel
  [ -e "$2" ] || kaiju run tools/import_asset.lua --project . --allow-save \
    --params "{\"source\":\"$1\",\"path\":\"$2\"}" >/dev/null
}
mkdir -p Content/Models Content/Materials Content/Textures Content/Sounds
import "Imports/$room.glb" "Content/Models/$room.glb"
import "Imports/${room}_col.glb" "Content/Models/${room}_col.glb"
import "Imports/${room}_col_metal.glb" "Content/Models/${room}_col_metal.glb"
for sound in Imports/sounds/*.wav; do
  import "$sound" "Content/Sounds/$(basename "$sound")"
done
python3 -I tools/extract_textures.py "Imports/$room.glb" Imports/textures | while read -r name texture blend; do
  out=Content/Materials/room_$name.material
  [ -e "$out" ] && continue
  ref=""
  if [ "$texture" != - ]; then
    ref=Content/Textures/$texture
    import "Imports/textures/$texture" "$ref" </dev/null
  fi
  kaiju run tools/room_material.lua --project . --allow-save </dev/null >/dev/null \
    --params "{\"name\":\"room_$name\",\"path\":\"$out\",\"texture\":\"$ref\",\"blend\":\"$blend\"}"
  echo "$out"
done
python3 -I tools/bind_materials.py
tools/build.sh # wandelt die neuen Assets für Editor und Spiel um
