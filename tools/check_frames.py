#!/usr/bin/env python3
"""Sucht Türrahmen, deren Flächen in derselben Ebene liegen wie der Raum.

Solche Flächen flackern, weil die Grafikkarte nicht entscheiden kann, welche
vorne ist. "frameScale" in tools/rooms.json zieht die Rahmen auseinander.
Aufruf: python3 -I tools/check_frames.py
"""
import json, math, struct, sys
from collections import defaultdict

NEAR = 0.0015   # Abstand in Metern, bis zu dem zwei Flächen flackern können
SMALL = 0.0002  # kleinere Überlappungen in Quadratmetern fallen nicht auf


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
                yield mesh.get("name"), tuple(points[k] for k in order[i:i + 3])


def flat(name, t):
    """Achse, Blickrichtung, Lage und Umriss eines Dreiecks, wenn es an einer Achse ausgerichtet ist."""
    u, v = ([t[k][i] - t[0][i] for i in range(3)] for k in (1, 2))
    n = [u[1] * v[2] - u[2] * v[1], u[2] * v[0] - u[0] * v[2], u[0] * v[1] - u[1] * v[0]]
    length = math.hypot(*n)
    axis = max(range(3), key=lambda i: abs(n[i]))
    if length < 2e-6 or abs(n[axis]) < 0.999 * length:
        return None
    return axis, n[axis] > 0, t[0][axis], [tuple(p[i] for i in range(3) if i != axis) for p in t], name


def area(p):
    return sum(a[0] * b[1] - b[0] * a[1] for a, b in zip(p, p[1:] + p[:1])) / 2


def common(first, second):
    """Gemeinsame Fläche zweier Dreiecke in einer Ebene."""
    if area(second) < 0:
        second = second[::-1]
    shape = first
    for a, b in zip(second, second[1:] + second[:1]):
        def side(p):
            return (b[0] - a[0]) * (p[1] - a[1]) - (b[1] - a[1]) * (p[0] - a[0])
        rest = []
        for p, q in zip(shape, shape[1:] + shape[:1]):
            fp, fq = side(p), side(q)
            if fp >= 0:
                rest.append(p)
            if fp * fq < 0:
                s = fp / (fp - fq)
                rest.append((p[0] + s * (q[0] - p[0]), p[1] + s * (q[1] - p[1])))
        shape = rest
        if len(shape) < 3:
            return 0
    return abs(area(shape))


plan = json.load(open("tools/rooms.json"))
scale = plan["frameScale"]
frame = list(triangles("door_frame"))
models, rooms, bad = {}, {r["name"]: r["model"] for r in plan["rooms"]}, 0
for name in set(rooms.values()):
    grid = models[name] = defaultdict(list)
    for f in filter(None, (flat(*t) for t in triangles(name))):
        grid[f[0], f[1], round(f[2] / 0.01)].append(f)
for d in plan["doors"]:
    if d.get("kind") == "gate" or d.get("frame") is False:
        continue
    turn, pos, grid = math.radians(d.get("yaw", 0)), d["pos"], models[rooms[d["room"]]]
    sin, cos = math.sin(turn), math.cos(turn)
    found = defaultdict(float)
    for name, t in frame:
        t = [[c * s for c, s in zip(p, scale)] for p in t]
        f = flat(name, [(pos[0] + cos * x + sin * z, pos[1] + y, pos[2] - sin * x + cos * z) for x, y, z in t])
        if not f or f[0] == 1 and not f[1] and abs(f[2] - pos[1]) < 0.01:
            continue  # die Unterseite auf dem Boden sieht niemand
        for step in (-1, 0, 1):
            for o in grid[f[0], f[1], round(f[2] / 0.01) + step]:
                if abs(o[2] - f[2]) <= NEAR:
                    size = common(f[3], o[3])
                    if size > SMALL:
                        found[f"{o[4]} bei {'xyz'[f[0]]}={f[2]:.3f}"] += size
    for place, size in found.items():
        bad += 1
        print(f"Türrahmen {d['name']} in {d['room']} flackert mit {place} ({size * 1e4:.0f} cm²)")
print(f"{len(plan['doors'])} Türen, {bad} flackernde Flächen")
sys.exit(bad > 0)
