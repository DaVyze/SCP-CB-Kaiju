#!/usr/bin/env bash
# Holt Türmodell, Türtöne und Handsymbol aus dem Original nach Imports/.
# Aufruf: tools/convert_door.sh /pfad/zu/scpcb (braucht ffmpeg)
set -euo pipefail
src=$(realpath "${1:?Pfad zum Original fehlt}")
cd "$(dirname "$0")/.."
source tools/env.sh
(cd src && go run ./cmd/doorconv -src "$src" -out ../Imports -replace ../Imports/replacements)
convert() { ffmpeg -nostdin -v error -y -i "$src/$1" -map_metadata -1 -bitexact "${@:3}" "Imports/$2"; }
wav=(-ac 1 -ar 48000 -c:a pcm_s16le) # einkanalig, sonst hat der Ton im Raum keinen Ort
for n in 1 2 3; do
  convert "SFX/Door/DoorOpen$n.ogg" "sounds/DoorOpen$n.wav" "${wav[@]}"
  convert "SFX/Door/DoorClose$n.ogg" "sounds/DoorClose$n.wav" "${wav[@]}"
done
for kind in Open Close; do
  for n in 1 2; do convert "SFX/Door/BigDoor$kind$n.ogg" "sounds/BigDoor$kind$n.wav" "${wav[@]}"; done
  for n in 1 2 3; do convert "SFX/Door/Elevator$kind$n.ogg" "sounds/ElevatorDoor$kind$n.wav" "${wav[@]}"; done
done
convert SFX/General/Elevator/Moving.ogg sounds/ElevatorMove.wav "${wav[@]}"
convert SFX/General/Elevator/Beep.ogg sounds/ElevatorBeep.wav "${wav[@]}"
convert SFX/Interact/LeverFlip.ogg sounds/Lever.wav "${wav[@]}"
convert SFX/Room/LockroomSiren.ogg sounds/Siren.wav "${wav[@]}"
convert SFX/Interact/Button.ogg sounds/Button.wav "${wav[@]}"
convert SFX/Interact/Button2.ogg sounds/ButtonLocked.wav "${wav[@]}"
convert GFX/handsymbol.png handsymbol.png -pix_fmt rgba
