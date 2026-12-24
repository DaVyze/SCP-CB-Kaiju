"""Holt die Texturen aus einem konvertierten Raum und gibt pro Fläche
"<Material> <Texturdatei oder -> <opaque|transparent>" aus."""
import json, struct, sys
from pathlib import Path

glb, out = Path(sys.argv[1]).read_bytes(), Path(sys.argv[2])
size = struct.unpack_from("<I", glb, 12)[0]
doc, binary = json.loads(glb[20:20 + size]), glb[28 + size:]
out.mkdir(parents=True, exist_ok=True)
seen = {}
for mesh in doc["meshes"]:
    mat = doc["materials"][mesh["primitives"][0]["material"]]
    ref = mat["pbrMetallicRoughness"].get("baseColorTexture")
    texture = "-"
    if ref:
        image = doc["images"][doc["textures"][ref["index"]]["source"]]
        view = doc["bufferViews"][image["bufferView"]]
        texture = image["name"].lower()
        (out / texture).write_bytes(binary[view["byteOffset"]:view["byteOffset"] + view["byteLength"]])
    blend = "transparent" if mat.get("alphaMode") == "BLEND" else "opaque"
    seen[mesh["name"][9:]] = (texture, blend)
for name, (texture, blend) in seen.items():
    print(name, texture, blend)
