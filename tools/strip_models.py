"""Entfernt die Bilder aus GLB-Modellen, die Materialien in Content/Materials
liefern sie schon. Sonst packt Kaiju jede Textur für jedes Modell noch einmal ins
Spiel. In Imports/ verweisen die Modelle weiter auf Imports/textures.
Aufruf: strip_models.py ZIELORDNER MODELL..."""
import json, struct, sys
from pathlib import Path


def strip(data: bytes) -> bytes:
    size = struct.unpack_from("<I", data, 12)[0]
    doc, blob = json.loads(data[20 : 20 + size]), data[28 + size :]
    if not doc.get("images"):
        return data
    drop = {image.get("bufferView") for image in doc.pop("images")}
    for key in ("textures", "samplers"):
        doc.pop(key, None)
    for material in doc.get("materials", []):
        material.get("pbrMetallicRoughness", {}).pop("baseColorTexture", None)
    views, moved, out = [], {}, bytearray()
    for i, view in enumerate(doc["bufferViews"]):
        if i in drop:
            continue
        start = view.get("byteOffset", 0)
        moved[i] = len(views)
        views.append({**view, "byteOffset": len(out)})
        out += blob[start : start + view["byteLength"]]
        out += bytes(-len(out) % 4)
    for accessor in doc["accessors"]:
        accessor["bufferView"] = moved[accessor["bufferView"]]
    doc["bufferViews"], doc["buffers"] = views, [{"byteLength": len(out)}]
    text = json.dumps(doc, separators=(",", ":")).encode()
    text += b" " * (-len(text) % 4)
    head = struct.pack("<4sIIII", b"glTF", 2, 28 + len(text) + len(out), len(text), 0x4E4F534A)
    return head + text + struct.pack("<II", len(out), 0x004E4942) + bytes(out)


if __name__ == "__main__":
    for path in map(Path, sys.argv[2:]):
        data, target = path.read_bytes(), Path(sys.argv[1]) / path.name
        new = strip(data)
        if not target.exists() or target.read_bytes() != new:
            target.write_bytes(new)
