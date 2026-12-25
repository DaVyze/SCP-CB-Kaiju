"""Verknüpft die Importmodelle mit den Materialien aus Content/Materials und
entfernt die unbeleuchteten Materialien, die der Import angelegt hat."""
import json, re
from pathlib import Path

models = Path("Content/Models")
index = models / ".kaiju.json"
data = json.loads(index.read_text())
ids = {n: f["id"] for n, f in json.loads(Path("Content/Materials/.kaiju.json").read_text())["files"].items()}
for name, entry in data["files"].items():
    for sub in entry.get("mesh", {}).get("Submeshes", []):
        surface = "white" if sub["Key"] == "collision" else sub["Key"][9:]
        sub["Material"] = ids[f"room_{surface}.material"]
for name in [n for n in data["files"] if re.search(r"_mat( \d+)?\.material$", n)]:
    del data["files"][name]
    (models / name).unlink()
index.write_text(json.dumps(data, indent=2) + "\n")
