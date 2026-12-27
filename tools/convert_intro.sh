#!/usr/bin/env bash
# Holt Figuren, Stimmen und Zellentüren der Einleitung aus dem Original nach Imports/.
# Die Räume und Akten holen tools/convert_rooms.sh und tools/convert_items.sh.
# Aufruf: tools/convert_intro.sh /pfad/zu/scpcb (braucht ffmpeg und ImageMagick)
set -euo pipefail
src=$(realpath "${1:?Pfad zum Original fehlt}")
cd "$(dirname "$0")/.."
source tools/env.sh
(cd src && go run ./cmd/figureconv -src "$src" -out ../Imports)
# Die übrigen Leute teilen sich das Modell mit der ersten Klasse D.
for look in classd2 scientist; do
  magick "$src/GFX/npcs/$look.jpg" -strip "PNG24:Imports/textures/figure_$look.png"
done
# Zellentüren: ein Flügel der normalen Tür mit der zweiten Türtextur.
magick "$src/GFX/map/Door02.jpg" -strip -quality 92 Imports/textures/door02.jpg
python3 -I - <<'P'
import json, struct
data = open("Imports/door_leaf.glb", "rb").read()
size = struct.unpack_from("<I", data, 12)[0]
text = data[20:20 + size].decode().rstrip().replace("door01", "door02").encode()
json.loads(text)
text += b" " * (-len(text) % 4)
rest = data[20 + size:]
open("Imports/door_cell.glb", "wb").write(struct.pack("<4sIIII", b"glTF", 2, 20 + len(text) + len(rest), len(text), 0x4E4F534A) + text + rest)
P
mkdir -p Imports/voices
# Stimmen bleiben Ogg, als WAV wären sie zehnmal so groß. Einkanalig, sonst haben sie im Raum keinen Ort.
voice() { ffmpeg -nostdin -v error -y -i "$src/SFX/$1.ogg" -map_metadata -1 -fflags +bitexact -flags:a +bitexact -ac 1 -ar 44100 -c:a libvorbis -q:a 4 "Imports/voices/$2.ogg"; }
intro=Room/Intro
for name in BeforeDoorOpen ExitCell ExitCellRefuse{1,2} CellGas{1,2} Escort{1,2} EscortRefuse{1,2} EscortPissedOff{1,2} EscortKill{1,2} EscortRun EscortDone{1..5} OhAndByTheWay; do
  voice "$intro/Guard/Ulgrin/$name" "$name"
done
for n in {1..5}; do
  voice "$intro/Guard/Conversation${n}a" "Conversation${n}a"
  voice "$intro/Guard/Conversation${n}b" "Conversation${n}b"
  voice "$intro/PA/scripted/scripted$n" "Announcement$n"
done
voice "$intro/PA/on" AnnouncementOn
voice "$intro/PA/off" AnnouncementOff
voice "$intro/Guard/Music1" GuardMusic
for name in EnterChamber Approach173 Problem Refuse{1..3}; do voice "$intro/Scientist/Franklin/$name" "$name"; done
for name in WTF1 WTF2 OhSh Alert1 Alert2; do voice "$intro/Guard/Balcony/$name" "$name"; done
for name in DontLikeThis Gasp; do voice "$intro/ClassD/$name" "$name"; done
for name in 173Chamber 173Vent Bang{1..3} Horror Light{1..3} See173; do voice "$intro/$name" "$name"; done
voice General/Gunshot Gunshot
