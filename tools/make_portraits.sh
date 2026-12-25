#!/usr/bin/env bash
# Zeichnet Ersatz für zwei Wandbilder des Originals, die Fotos echter Menschen
# mit unklaren Rechten zeigen. tools/convert_rooms.sh nimmt das Ergebnis aus
# Imports/replacements. Die Aufteilung der Bilder bleibt gleich. Braucht ImageMagick.
set -euo pipefail
cd "$(dirname "$0")/.."
out=Imports/replacements
head() { # Breite Höhe Hintergrund Schatten: Umriss einer Person
  local w=$1 h=$2
  magick -size "${w}x$h" "radial-gradient:$3-$4" -fill '#1b1b1b' \
    -draw "ellipse $((w / 2)),$((h * 42 / 100)) $((h * 15 / 100)),$((h * 20 / 100)) 0,360" \
    -draw "ellipse $((w / 2)),$h $((h * 34 / 100)),$((h * 36 / 100)) 180,360" \
    -blur 0x1 -seed 7 -attenuate .25 +noise Gaussian "$5"
}
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
head 147 192 '#b0b0b0' '#5a5a5a' "$tmp/1.png"
head 194 215 '#a4a4a4' '#4c4c4c' "$tmp/2.png"
head 149 212 '#bcbcbc' '#666666' "$tmp/3.png"
magick -size 512x512 xc:white "$tmp/1.png" -geometry +0+0 -composite "$tmp/2.png" -geometry +147+0 -composite \
  "$tmp/3.png" -geometry +341+0 -composite -colorspace Gray -type TrueColor -fill '#303030' -pointsize 20 -font Liberation-Mono \
  -annotate +12+258 'Dr. A. Weiss' -annotate +12+290 'Dr. K. Lindner' -annotate +12+322 'Dr. M. Brandt' \
  -strip -quality 92 "$out/doctors.jpg"
head 116 116 '#9a8574' '#4a3c33' "$tmp/4.png"
magick -size 128x128 xc:'#191512' "$tmp/4.png" -gravity center -composite -strip -quality 92 "$out/larry.jpg"
