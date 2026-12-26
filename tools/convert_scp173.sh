#!/usr/bin/env bash
# Holt die Töne von SCP-173 und dem Stromausfall aus dem Original nach Imports/sounds.
# Aufruf: tools/convert_scp173.sh /pfad/zu/scpcb (braucht ffmpeg)
set -euo pipefail
src=$(realpath "${1:?Pfad zum Original fehlt}")
cd "$(dirname "$0")/.."
convert() { ffmpeg -nostdin -v error -y -i "$src/SFX/$1.ogg" -map_metadata -1 -bitexact -ac 1 -ar 48000 -c:a pcm_s16le "Imports/sounds/$2.wav"; }
convert SCP/173/StoneDrag StoneDrag
for n in 1 2 3; do
  convert "SCP/173/NeckSnap$n" "NeckSnap$n"
  convert "SCP/173/Rattle$n" "Rattle$n"
done
convert Horror/Horror3 Horror1
convert Horror/Horror4 Horror2
convert Door/DoorOpen173 DoorOpen173
convert Room/Blackout Blackout
