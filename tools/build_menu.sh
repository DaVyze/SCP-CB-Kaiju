#!/usr/bin/env bash
# Legt die Stage "Start" mit dem Startmenü an, macht sie zur ersten Stage des
# Spiels und setzt das Pausenmenü in die Stages "Main" und "Intro". Alle bekommen ihre Musik.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
for name in Start Intro; do python3 -I tools/new_stage.py "$name"; done
python3 -I - <<'P'
import json
from pathlib import Path

stage = Path("Content/Start.stage")
project = Path("database/project.json")
data = json.loads(project.read_text())
data["EntryPointStage"] = json.loads(stage.read_text())["Id"]
project.write_text(json.dumps(data, separators=(",", ":")))
P
menu() { # Stage Pause Bildschirm Ziel Musik
  kaiju run tools/build_menu.lua --project . --stage "$1" --allow-save \
    --params "{\"pause\":$2,\"screen\":\"$3\",\"stage\":\"Content/$4.stage\",\"music\":\"$5\",\"again\":\"Content/$1.stage\"}"
}
menu Start false StartMenu Main Menu
kaiju run tools/light_menu.lua --project . --stage Start --allow-save
menu Main true PauseMenu Start Intro
menu Intro true PauseMenu Start Intro
