#!/usr/bin/env bash
# Ersetzt das Foto auf dem Warnschild von SCP-173 durch ein geschwärztes Feld.
# Die Rechte an der abgebildeten Skulptur sind ungeklärt. Der Raumkonverter
# nimmt das Ergebnis aus Imports/replacements anstelle des Originals.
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
magick "$maps/label173.jpg" "$tmp/panel.png" -geometry +262+256 -composite -quality 92 Imports/replacements/label173.jpg
