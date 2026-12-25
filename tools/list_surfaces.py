"""Gibt pro Fläche eines konvertierten Modells aus:
"<Material> <Texturdatei oder -> <opaque|transparent> <Farbe als [r,g,b]>"."""
import json, struct, sys
from pathlib import Path

glb = Path(sys.argv[1]).read_bytes()
size = struct.unpack_from("<I", glb, 12)[0]
doc = json.loads(glb[20:20 + size])
seen = {}
for mesh in doc["meshes"]:
    mat = doc["materials"][mesh["primitives"][0]["material"]]
    ref = mat["pbrMetallicRoughness"].get("baseColorTexture")
    texture = "-"
    if ref:
        texture = Path(doc["images"][doc["textures"][ref["index"]]["source"]]["uri"]).name
    blend = "transparent" if mat.get("alphaMode") == "BLEND" else "opaque"
    # Fehlende Texturen markiert der Konverter mit Grau statt Weiß.
    tint = mat["pbrMetallicRoughness"].get("baseColorFactor", [1, 1, 1])[:3]
    seen[mesh["name"][9:]] = (texture, blend, json.dumps(tint, separators=(",", ":")))
for name, (texture, blend, tint) in seen.items():
    print(name, texture, blend, tint)
