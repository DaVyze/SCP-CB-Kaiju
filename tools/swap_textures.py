"""Übernimmt Texturen, die jetzt ein anderes Format haben, zum Beispiel PNG statt
JPEG. Die ID in Kaiju bleibt gleich, deshalb gelten alle Materialien weiter."""
import json, shutil
from pathlib import Path

source, content = Path("Imports/textures"), Path("Content/Textures")
index = content / ".kaiju.json"
data = json.loads(index.read_text())
files = data["files"]
for new in sorted(source.iterdir()):
    old = new.with_suffix(".jpg" if new.suffix == ".png" else ".png").name
    if new.name in files or old not in files:
        continue
    files[new.name] = files.pop(old)
    (content / old).unlink()
    shutil.copy(new, content / new.name)
    print(f"ersetzt: {old} durch {new.name}")
data["files"] = dict(sorted(files.items()))
if json.dumps(data) != json.dumps(json.loads(index.read_text())):
    index.write_text(json.dumps(data, indent=2) + "\n")
