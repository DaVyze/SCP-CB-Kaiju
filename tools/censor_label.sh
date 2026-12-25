#!/usr/bin/env bash
# Ersetzt das Foto auf dem Warnschild von SCP-173 durch ein geschwärztes Feld und
# ergänzt das Schild von SCP-1123.
# Die Rechte an der abgebildeten Skulptur sind ungeklärt. Der Raumkonverter
# nimmt das Ergebnis aus Imports/replacements anstelle des Originals. Alle
# Metadaten außer dem Farbprofil fallen weg, darin steckt eine Vorschau mit Foto.
# Aufruf: tools/censor_label.sh ../scpcb (braucht ImageMagick und Fira Sans)
set -euo pipefail
cd "$(dirname "$0")/.."
maps=${1:?Ordner des Originals}/GFX/map
font=$(fc-match -f '%{file}' 'Fira Sans Condensed:weight=210')
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
# Abnutzung aus dem leeren Teil des SCP-Logos, damit das Feld zum Schild passt
magick "$maps/scplogo.jpg" -crop 512x130+0+0 +repage -resize '236x243!' -colorspace gray -negate -level 5%,60% "$tmp/wear.png"
magick -size 236x243 xc:'#0b0b0b' -fill '#d8d8d8' -font "$font" -gravity center \
  -pointsize 42 -annotate +0-24 '[REDACTED]' -pointsize 17 -annotate +0+18 'IMAGE WITHHELD' \
  -annotate +0+40 'BY ORDER OF O5 COMMAND' "$tmp/panel.png"
magick "$tmp/panel.png" \( "$tmp/wear.png" -evaluate multiply 0.55 \) -compose screen -composite "$tmp/panel.png"
mkdir -p Imports/replacements
magick "$maps/label173.jpg" "$tmp/panel.png" -geometry +262+256 -composite +profile '!icc,*' -define png:exclude-chunks=date,time Imports/replacements/label173.png
# Das Schild von SCP-1123 fehlt im Original ganz. Es entsteht aus dem Kopf eines
# anderen Schilds der Klasse Safe, Text und einem Warnfeld ohne Foto.
magick "$maps/scplogo.jpg" -crop 512x130+0+0 +repage -resize '512x382!' -colorspace gray -level 0%,85% -evaluate multiply 0.12 "$tmp/paper.png"
magick -size 512x382 xc:'#f0f0f0' "$tmp/paper.png" -compose minus_src -composite -fill '#111111' -font "$font" \
  -pointsize 58 -annotate +22+62 'SCP-1123' -pointsize 47 -annotate +22+116 'OBJECT CLASS: SAFE' \
  -fill '#1fd21f' -draw 'rectangle 20,140 246,366' -fill none -stroke '#111111' -strokewidth 9 -draw 'polygon 133,168 226,330 40,330' \
  -fill '#111111' -stroke none -pointsize 110 -gravity north -annotate -123+205 '!' -gravity northwest \
  -pointsize 30 -annotate +266+190 'DO NOT TOUCH' -annotate +266+226 'WITH BARE SKIN' -pointsize 21 -annotate +266+270 'GLOVES ARE' -annotate +266+296 'MANDATORY' "$tmp/body.png"
magick "$maps/label914.jpg" "$tmp/body.png" -geometry +0+130 -compose over -composite +profile '!icc,*' -define png:exclude-chunks=date,time Imports/replacements/label1123.png
