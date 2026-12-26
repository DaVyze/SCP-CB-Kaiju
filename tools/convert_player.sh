#!/usr/bin/env bash
# Holt die Symbole der Anzeigen und das Keuchen aus dem Original nach Imports/.
# Aufruf: tools/convert_player.sh /pfad/zu/scpcb (braucht ffmpeg und ImageMagick)
set -euo pipefail
src=$(realpath "${1:?Pfad zum Original fehlt}")
cd "$(dirname "$0")/.."
# Die Symbole sind nur 30 Pixel groß und haben einen schwarzen Grund. Helligkeit
# wird zu Deckkraft, damit in der Bildmitte kein Kasten steht, und die Kanten
# werden für große Bildschirme geglättet.
for icon in BlinkIcon sprinticon sneakicon; do
  magick "$src/GFX/$icon.png" -colorspace gray -resize 1600% -blur 0x5 -level 38%,56% -resize 128x128 "Imports/icon_mask.png"
  magick -size 128x128 xc:white Imports/icon_mask.png -alpha off -compose CopyOpacity -composite -strip "PNG32:Imports/${icon,,}.png"
done
rm Imports/icon_mask.png
# Dunkler Rand beim Schleichen für den Browser, Verlauf wie im Kameraeffekt sneak_edge.
magick -size 256x256 xc:black -alpha set -channel A \
  -fx 'dd=hypot((i+0.5)/w-0.5,(j+0.5)/h-0.5); ss=min(max((dd-0.25)/0.46,0),1); 0.85*ss*ss*(3-2*ss)' -strip PNG32:Imports/sneakedge.png
for n in 0 1 2 3; do
  ffmpeg -nostdin -v error -y -i "$src/SFX/Character/D9341/breath$n.ogg" -map_metadata -1 -bitexact \
    -ac 1 -ar 48000 -c:a pcm_s16le "Imports/sounds/Breath$n.wav"
done
