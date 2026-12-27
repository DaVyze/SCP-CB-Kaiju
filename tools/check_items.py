#!/usr/bin/env python3
"""Prüft, dass kein Gegenstand im Spiel schwebt oder versinkt.

Beim Start fallen Gegenstände auf die feste Fläche darunter. Sie muss so hoch
liegen wie die sichtbare, sonst "blocks" in src/roomconv/convert.go ergänzen.
Aufruf: python3 -I tools/check_items.py   (Endet mit 1, wenn etwas schwebt.)
"""
import json, math, sys
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).parent))
from room_space import triangles

SLACK = 0.02  # so viel Luft fällt nicht auf


def placed(part):
    """Dreiecke eines Teils im Raum: Größe, Neigung um x, Drehung um y, Ort."""
    size = part.get("scale", 1)
    size = size if isinstance(size, list) else [size] * 3
    pitch, yaw = math.radians(part.get("pitch", 0)), math.radians(part.get("yaw", 0))
    pos = part.get("pos", [0, 0, 0])
    for t in triangles(part["model"]):
        out = []
        for p in t:
            x, y, z = (a * b for a, b in zip(p, size))
            y, z = y * math.cos(pitch) - z * math.sin(pitch), y * math.sin(pitch) + z * math.cos(pitch)
            x, z = x * math.cos(yaw) + z * math.sin(yaw), -x * math.sin(yaw) + z * math.cos(yaw)
            out.append((x + pos[0], y + pos[1], z + pos[2]))
        yield out


def height(t, x, z):
    """Höhe des Dreiecks über dem Punkt oder None."""
    (ax, ay, az), (bx, by, bz), (cx, cy, cz) = t
    d = (bz - cz) * (ax - cx) + (cx - bx) * (az - cz)
    if abs(d) < 1e-9: return None
    u = ((bz - cz) * (x - cx) + (cx - bx) * (z - cz)) / d
    v = ((cz - az) * (x - cx) + (ax - cx) * (z - cz)) / d
    if min(u, v, 1 - u - v) < 0: return None
    return u * ay + v * by + (1 - u - v) * cy


def main():
    count = wrong = 0
    for plan in ("rooms", "intro"):
        for room in json.load(open(f"tools/{plan}.json"))["rooms"]:
            if not room.get("items"): continue
            parts = [{"model": room["model"], "solid": True}] + room.get("extras", [])
            seen = [t for p in parts for t in placed(p)]
            solid = [t for p in parts if p.get("solid") for end in ("_col", "_col_metal") if Path(f"Imports/{p['model']}{end}.glb").exists()
                     for t in placed(p | {"model": p["model"] + end})]
            for item in room["items"]:
                count += 1
                x, y, z = item["pos"]
                below = [max((h for t in faces if (h := height(t, x, z)) is not None and h <= y), default=-math.inf) for faces in (seen, solid)]
                if below[1] == -math.inf or abs(below[0] - below[1]) > SLACK:
                    wrong += 1
                    print(f"{room['name']}: unter {item.get('name', item['kind'])} ist auf {below[0]:.3f} m etwas zu sehen, fest ist es auf {below[1]:.3f} m")
    print(f"{count} Gegenstände, {wrong} schweben")
    return wrong > 0


if __name__ == "__main__":
    sys.exit(main())
