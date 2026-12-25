#!/usr/bin/env python3
"""Berechnet den Platz, den jeder Raum belegt, als Liste von Kästen in Metern.

Der Kartengenerator stellt Räume nur so auf, dass sich die Kästen nicht schneiden.
Schreibt tools/spaces.json, nötig nach neuen oder geänderten Räumen.
Aufruf: python3 -I tools/room_space.py
"""
import json, math, struct
from concurrent.futures import ProcessPoolExecutor

EDGE = 4.45  # Türrahmen und Wände dürfen so weit über das Feld ragen
GAP = 6      # höhere Hohlräume trennen Stockwerke


def triangles(name):
    data = open(f"Imports/{name}.glb", "rb").read()
    size = struct.unpack("<I", data[12:16])[0]
    doc, body = json.loads(data[20:20 + size]), data[28 + size:]

    def read(index):
        a = doc["accessors"][index]
        v = doc["bufferViews"][a["bufferView"]]
        n = {"SCALAR": 1, "VEC3": 3}[a["type"]]
        kind = {5126: "f", 5125: "I", 5123: "H"}[a["componentType"]]
        start = v.get("byteOffset", 0) + a.get("byteOffset", 0)
        step = v.get("byteStride") or n * struct.calcsize(kind)
        return [struct.unpack_from(f"<{n}{kind}", body, start + step * i) for i in range(a["count"])]

    for mesh in doc["meshes"]:
        for p in mesh["primitives"]:
            points, order = read(p["attributes"]["POSITION"]), [i[0] for i in read(p["indices"])]
            for i in range(0, len(order), 3):
                yield [points[k] for k in order[i:i + 3]]


def inside(v):
    return max(-3.99, min(3.99, v)) if abs(v) <= EDGE else v


def space(name):
    """Kästen aus Säulen von einem Quadratmeter, gleich hohe zusammengefasst."""
    columns = {}
    for a, b, c in triangles(name):
        n = max(1, math.ceil(max(math.dist(a, b), math.dist(b, c), math.dist(c, a)) / 0.4))
        for i in range(n + 1):
            for j in range(n + 1 - i):
                k = n - i - j
                x, y, z = ((i * p + j * q + k * r) / n for p, q, r in zip(a, b, c))
                columns.setdefault((math.floor(inside(x)), math.floor(inside(z))), set()).add(round(y, 1))
    layers = {}
    for at, heights in columns.items():
        heights = sorted(heights)
        low = last = heights[0]
        for y in heights[1:] + [math.inf]:
            if y - last > GAP:
                layers.setdefault((math.floor(low + 0.3), math.ceil(last - 0.3)), set()).add(at)
                low = y
            last = y
    boxes = []
    for (low, high), cells in sorted(layers.items()):
        high = max(high, low + 1)
        while cells:
            x, z = min(cells)
            w = d = 1
            while (x + w, z) in cells:
                w += 1
            while all((x + i, z + d) in cells for i in range(w)):
                d += 1
            cells -= {(x + i, z + j) for i in range(w) for j in range(d)}
            boxes.append([x, low, z, x + w, high, z + d])
    return name, boxes


if __name__ == "__main__":
    models = sorted({r["model"] for r in json.load(open("tools/rooms.json"))["rooms"]})
    with ProcessPoolExecutor(8) as pool:
        found = dict(pool.map(space, models))
    with open("tools/spaces.json", "w") as f:
        f.write("{\n" + ",\n".join(f'  "{m}": {json.dumps(b)}' for m, b in found.items()) + "\n}\n")
    print(f"{len(found)} Räume, {sum(map(len, found.values()))} Kästen")
