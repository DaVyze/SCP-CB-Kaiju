"""Legt eine leere Stage an, falls es sie noch nicht gibt. Kaiju kann das nur im Editor.
Aufruf: new_stage.py NAME"""
import json, sys, uuid
from pathlib import Path

index, stage = Path("Content/.kaiju.json"), Path(f"Content/{sys.argv[1]}.stage")
if not stage.exists():
    id = str(uuid.uuid4())
    stage.write_text(json.dumps({"Id": id, "Entities": []}, indent=2))
    data = json.loads(index.read_text())
    data["files"][stage.name] = {"id": id}
    index.write_text(json.dumps(data, indent=2) + "\n")
