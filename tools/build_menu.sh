#!/usr/bin/env bash
# Legt die Stage "Start" mit dem Startmenü an, macht sie zur ersten Stage des
# Spiels und setzt das Pausenmenü in die Stage "Main". Beide bekommen ihre Musik.
set -euo pipefail
cd "$(dirname "$0")/.."
source tools/env.sh
python3 -I - <<'P'
import json, uuid
from pathlib import Path

# Kaiju kann neue Stages nur im Editor anlegen, daher hier eine leere Datei.
index, stage = Path("Content/.kaiju.json"), Path("Content/Start.stage")
if not stage.exists():
    id = str(uuid.uuid4())
    stage.write_text(json.dumps({"Id": id, "Entities": []}, indent=2))
    data = json.loads(index.read_text())
    data["files"]["Start.stage"] = {"id": id}
    index.write_text(json.dumps(data, indent=2) + "\n")
project = Path("database/project.json")
data = json.loads(project.read_text())
data["EntryPointStage"] = json.loads(stage.read_text())["Id"]
project.write_text(json.dumps(data, separators=(",", ":")))
P
menu() { # Stage Pause Bildschirm Ziel Musik
  kaiju run tools/build_menu.lua --project . --stage "$1" --allow-save \
    --params "{\"pause\":$2,\"screen\":\"$3\",\"stage\":\"Content/$4.stage\",\"music\":\"$5\"}"
}
menu Start false StartMenu Main Menu
kaiju run tools/light_menu.lua --project . --stage Start --allow-save
menu Main true PauseMenu Start Intro
