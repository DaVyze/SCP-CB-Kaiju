#!/usr/bin/env bash
# Importiert die konvertierten Räume, Möbel und Türen samt Texturen und Tönen und legt für jede Fläche ein
# beleuchtetes Material an. Geänderte Räume, Texturen und Töne werden erneuert,
# vorhandene Materialien bleiben, damit eigene Änderungen erhalten bleiben.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
models=() # Räume, Möbel und Türen
for file in Imports/*.glb; do models+=("$(basename "$file" .glb)"); done
later=$(mktemp) stripped=$(mktemp -d Imports/ohne_bilder.XXXX); trap 'rm -rf "$later" "$stripped"' EXIT
python3 -I tools/strip_models.py "$stripped" Imports/*.glb # so liegen die Modelle in Content/
python3 -I tools/swap_textures.py
tools/build.sh # Kaiju speichert nur, wenn alles Vorhandene schon umgewandelt ist
import() { # Quelle Ziel
  cmp -s "$1" "$2" && return # Content/ enthält eine Kopie der Quelle
  if [ -e "$2" ]; then
    echo "aktualisiert: $2"
    case "$2" in *.glb) ;; *) printf '%s\n' "$1" "$2" >>"$later"; return ;; esac
  fi
  kaiju run tools/import_asset.lua --project . --allow-save \
    --params "{\"source\":\"$1\",\"path\":\"$2\"}" >/dev/null
}
mkdir -p Content/Models Content/Materials Content/Textures Content/Sounds Content/Music Content/Voices
for model in "${models[@]}"; do
  cmp -s "$stripped/$model.glb" "Content/Models/$model.glb" ||
    import "$stripped/$model.glb" "Content/Models/$model.glb"
done
for sound in Imports/sounds/*.wav; do
  import "$sound" "Content/Sounds/$(basename "$sound")"
done
for music in Imports/music/*.ogg; do
  import "$music" "Content/Music/$(basename "$music")"
done
for voice in Imports/voices/*.ogg; do
  import "$voice" "Content/Voices/$(basename "$voice")"
done
# Verdeckung 1, Rauheit 0.8, Metall 0 in den Farbkanälen Rot, Grün, Blau.
import Imports/room_orm.png Content/Textures/room_orm.png
for icon in handsymbol blinkicon sprinticon sneakicon sneakedge; do
  import "Imports/$icon.png" "Content/Textures/$icon.png"
done
for picture in Imports/items/*.*; do # Gegenstände und lesbare Akten
  name=$(basename "$picture")
  case "$name" in page_*) import "$picture" "Content/Textures/$name"; continue ;; esac
  import "$picture" "Content/Textures/item_$name"
  out="Content/Materials/item_${name%.*}.material"
  [ -e "$out" ] && continue
  kaiju run tools/room_material.lua --project . --allow-save </dev/null >/dev/null \
    --params "{\"name\":\"item_${name%.*}\",\"path\":\"$out\",\"texture\":\"Content/Textures/item_$name\",\"blend\":\"opaque\",\"tint\":[0.9,0.9,0.9]}"
  echo "$out"
done
for model in "${models[@]}"; do
  case "$model" in *_col | *_col_metal) continue ;; esac
  python3 -I tools/list_surfaces.py "Imports/$model.glb"
done | sort -u | while read -r name texture blend tint; do
  out=Content/Materials/room_$name.material
  ref=""
  if [ "$texture" != - ]; then
    ref=Content/Textures/$texture
    import "Imports/textures/$texture" "$ref" </dev/null
  fi
  [ -e "$out" ] && continue
  glow=null glowMap=null
  case $name in
    lampbulb) glow=6 ;;
    screen_*) tint=[0.05,0.05,0.05] glow=1.5 glowMap="\"$ref\"" ;; # Bildschirme leuchten schwach
    lampcable) tint=[0.45,0.45,0.45] glow=0.05 ;; # hebt sich immer von der dunklen Decke ab
  esac
  kaiju run tools/room_material.lua --project . --allow-save </dev/null >/dev/null \
    --params "{\"name\":\"room_$name\",\"path\":\"$out\",\"texture\":\"$ref\",\"blend\":\"$blend\",\"tint\":$tint,\"glow\":$glow,\"glowMap\":$glowMap}"
  echo "$out"
done
for look in classd2 scientist; do # weitere Leute mit dem Modell der Klasse D
  import "Imports/textures/figure_$look.png" "Content/Textures/figure_$look.png"
  [ -e "Content/Materials/room_figure_$look.material" ] ||
    kaiju run tools/room_material.lua --project . --allow-save </dev/null >/dev/null \
      --params "{\"name\":\"room_figure_$look\",\"path\":\"Content/Materials/room_figure_$look.material\",\"texture\":\"Content/Textures/figure_$look.png\",\"blend\":\"opaque\",\"tint\":[1,1,1]}"
done
for out in Content/Materials/room_screen_*.material; do # Monitore beleben
  grep -q '"id": *"phase"' "$out" && continue
  case "$out" in
    *_offline*) blink='"box":[0.26,0.24,0.74,0.36],"blink":2.6,"below":0.34' ;; # OFFLINE
    *) blink='"box":[0.775,0.09,0.815,0.145],"blink":1.2,"below":0.08' ;; # Punkt vor REC
  esac
  kaiju run tools/screen_material.lua --project . --allow-save </dev/null >/dev/null --params "{\"path\":\"$out\",$blink}"
  echo "belebt: $out"
done
[ -e Content/Materials/room_lamp_glow.material ] ||
  kaiju run tools/lamp_glow.lua --project . --allow-save </dev/null >/dev/null
[ -e Content/Materials/room_lamp_reflector.material ] ||
  kaiju run tools/lamp_shade.lua --project . --allow-save </dev/null >/dev/null
[ -e Content/Materials/room_lampbulb_red.material ] || # rote Birne der Sackgasse
  kaiju run tools/room_material.lua --project . --allow-save </dev/null >/dev/null \
    --params '{"name":"room_lampbulb_red","path":"Content/Materials/room_lampbulb_red.material","texture":"","blend":"opaque","tint":[1,0.1,0.06],"glow":6,"glowMap":"'"$(ls Content/Textures/red.*)"'"}'
[ -e Content/Materials/void.material ] || # Schwarz hinter Lücken in den Räumen
  kaiju run tools/room_material.lua --project . --allow-save </dev/null >/dev/null \
    --params '{"name":"void","path":"Content/Materials/void.material","texture":"","blend":"opaque","tint":[0,0,0]}'
[ -e Content/Materials/sneak_edge.material ] ||
  kaiju run tools/sneak_material.lua --project . --allow-save </dev/null >/dev/null
python3 -I tools/bind_materials.py
python3 -I tools/stock_materials.py
while read -r from && read -r to; do cp "$from" "$to"; done <"$later"
python3 -I tools/strip_models.py Content/Models Imports/*.glb
tools/build.sh # wandelt die neuen Assets für Editor und Spiel um
