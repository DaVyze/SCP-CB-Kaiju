"""Schneidet die Monitorbilder des Leitstands aus und macht aus jedem eine Fläche
als Modell Imports/screen_*.glb. Aufruf: make_screens.py <Ordner GFX des Originals>
<Ordner Imports>, sonst über tools/convert_rooms.sh (braucht ImageMagick)."""
import json, shutil, struct, subprocess, sys
from pathlib import Path

gfx, out = Path(sys.argv[1]), Path(sys.argv[2])
WIDTH, HEIGHT = 0.95, 0.95  # die Stage streckt die Fläche auf den Monitor


def screen(name, source, size, frame):
    texture, better = out / "textures" / f"{name}.png", out / "replacements" / f"{name}.png"
    texture.parent.mkdir(exist_ok=True)
    if better.exists():
        shutil.copy(better, texture)
    else:
        subprocess.run(["magick", gfx / source, "-crop", f"{size}x{size}+{frame * size}+0", "+repage", "-strip", texture], check=True)
    texture.with_suffix(".jpg").unlink(missing_ok=True)
    x, y = WIDTH / 2, HEIGHT / 2
    parts = [struct.pack("<12f", -x, -y, 0, x, -y, 0, x, y, 0, -x, y, 0), struct.pack("<12f", *[0, 0, 1] * 4),
             struct.pack("<8f", 0, 1, 1, 1, 1, 0, 0, 0), struct.pack("<6I", 0, 1, 2, 0, 2, 3)]
    views, data = [], b""
    for part in parts:
        views.append({"buffer": 0, "byteOffset": len(data), "byteLength": len(part)})
        data += part + b"\0" * (-len(part) % 4)
    accessor = lambda view, count, kind, component=5126, **more: {"bufferView": view, "count": count, "type": kind, "componentType": component, **more}
    doc = {"asset": {"version": "2.0"}, "scene": 0, "scenes": [{"nodes": [0]}],
           "nodes": [{"name": f"surf_000_{name}", "mesh": 0}],
           "meshes": [{"name": f"surf_000_{name}", "primitives": [{"attributes": {"POSITION": 0, "NORMAL": 1, "TEXCOORD_0": 2}, "indices": 3, "material": 0}]}],
           "accessors": [accessor(0, 4, "VEC3", min=[-x, -y, 0], max=[x, y, 0]), accessor(1, 4, "VEC3"), accessor(2, 4, "VEC2"), accessor(3, 6, "SCALAR", 5125)],
           "materials": [{"name": name, "pbrMetallicRoughness": {"baseColorTexture": {"index": 0}}}], "textures": [{"source": 0}],
           "images": [{"name": f"{name}.png", "mimeType": "image/png", "uri": f"textures/{name}.png"}], "bufferViews": views, "buffers": [{"byteLength": len(data)}]}
    text = json.dumps(doc).encode()
    text += b" " * (-len(text) % 4)
    glb = struct.pack("<4sII", b"glTF", 2, 28 + len(text) + len(data)) + struct.pack("<I4s", len(text), b"JSON") + text + struct.pack("<I4s", len(data), b"BIN\0") + data
    (out / f"{name}.glb").write_bytes(glb)


for frame in range(8):
    screen(f"screen_{frame}", "SL_monitors.jpg", 256, frame)
screen("screen_gate", "SL_monitors_checkpoint.jpg", 512, 2)
screen("screen_offline", "SL_monitors_checkpoint.jpg", 512, 3)
