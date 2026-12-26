#!/usr/bin/env bash
# Holt Akten, Zugangskarten und Geräusche der Gegenstände aus dem Original nach Imports/.
# Fotos in Akten, deren Rechte ungeklärt sind, weichen einem geschwärzten Feld.
# Aufruf: tools/convert_items.sh /pfad/zu/scpcb (braucht ffmpeg, ImageMagick und Fira Sans)
set -euo pipefail
src=$(realpath "${1:?Pfad zum Original fehlt}")
cd "$(dirname "$0")/.."
font=$(fc-match -f '%{file}' 'Fira Sans Condensed:weight=210')
mkdir -p Imports/items
declare -A photo=( # Breite x Höhe + Abstand von links und oben
  [doc035]=182x234+384+126 [doc049]=186x268+379+120 [doc1048]=216x166+340+126 [doc106]=200x272+360+126
  [doc1123]=217x228+342+128 [doc1499]=238x184+326+126 [doc173]=216x220+345+130 [doc427]=192x320+360+120 [doc513]=171x176+375+128
  [doc682]=230x174+331+128 [doc860]=256x150+304+128 [doc895]=202x250+351+128)
for page in $(python3 -I -c '
import json
rooms = [r for plan in ("rooms", "intro") for r in json.load(open(f"tools/{plan}.json"))["rooms"]]
print(*sorted({"doc173"} | {i["page"] for r in rooms for i in r.get("items", []) if "page" in i}))'); do
  file=$(find "$src/GFX/items" -iname "$page.jpg" -o -iname "$page.png" | head -1)
  args=()
  if box=${photo[$page]:-} && [ -n "$box" ]; then
    size=${box%%+*}
    args=(\( -size "$size" xc:'#0b0b0b' -fill '#d8d8d8' -font "$font" -gravity center -pointsize 26 -annotate +0-8 '[REDACTED]' \
      -pointsize 11 -annotate +0+14 'IMAGE WITHHELD' +gravity \) -geometry "+${box#*+}" -composite)
  fi
  magick "$file" "${args[@]}" -strip -quality 90 "Imports/items/page_$page.jpg"
done
for n in 1 2 3 4 5; do # nur der bedruckte Teil, im Verhältnis einer echten Karte
  magick "$src/GFX/items/keycard$n.jpg" -gravity north -crop 128x81+0+26 +repage -filter Lanczos -resize 512x -strip "Imports/items/card_$n.png"
done
magick -size 512x324 xc:'#ece6d8' -font "$font" -fill '#a81414' -pointsize 170 -gravity northwest -annotate +40+60 'A' -draw 'translate 340,120 path "M 0,40 C -90,-40 -110,60 0,140 C 110,60 90,-40 0,40 Z"' -strip Imports/items/card_play.png
magick "$src/GFX/items/eyedrops.jpg" -gravity northwest -crop 150x66+82+181 +repage -filter Lanczos -resize 512x -strip Imports/items/eyedrops.png
magick "$src/GFX/items/papertexture.jpg" -strip -quality 92 Imports/items/paper.jpg
convert() { ffmpeg -nostdin -v error -y -i "$src/SFX/$1.ogg" -map_metadata -1 -bitexact -ac 1 -ar 48000 -c:a pcm_s16le "Imports/sounds/$2.wav"; }
for n in 0 1 2; do convert "Interact/PickItem$n" "PickItem$n"; done
convert Interact/KeycardUse1 CardYes
convert Interact/KeycardUse2 CardNo
for name in Refining DoorOpen DoorClose PlayerUse PlayerDeath; do convert "SCP/914/$name" "914$name"; done
