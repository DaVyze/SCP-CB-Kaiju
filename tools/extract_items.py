#!/usr/bin/env python3
"""Liest Kartentüren und Gegenstände aus dem Original und trägt sie in rooms.json ein.

Aufruf: python3 -I tools/extract_items.py ORDNER_DES_ORIGINALS
Türen bekommen "card" (nötige Stufe), Räume "items" (Art, Ort im Raum in Metern).
"""
import json, re, sys
from pathlib import Path

SCALE = 256  # Einheiten je Meter (RoomScale 8/2048)
KINDS = {f"key{n}": f"Card{n}" for n in range(1, 6)} | {"eyedrops": "Eyedrops", "paper": "Paper"}


def split(args):
    out, depth, part = [], 0, ""
    for c in args:
        if c == "(": depth += 1
        if c == ")":
            if depth == 0: break
            depth -= 1
        if c == "," and depth == 0:
            out.append(part.strip()); part = ""
        else: part += c
    return out + [part.strip()]


def number(term, axis):
    term = re.sub(rf"r\\{axis}|RoomScale|\*", "", term).replace(" ", "")
    if not re.fullmatch(r"[-+.\d]*", term): return None
    return sum(float(n) for n in re.findall(r"[-+]?\d+\.?\d*", term)) / SCALE


def original(folder):
    text = (Path(folder) / "MapSystem.bb").read_text("latin1").replace("\r", "")
    body = text[text.index("Function FillRoom("):]
    body = body[:body.index("End Function")]
    papers = {}
    for m in re.finditer(r'CreateItemTemplate\("([^"]+)", *"paper",[^,]*,[^,]*, *"([^"]+)"', (Path(folder) / "Items.bb").read_text("latin1")):
        papers[m[1]] = m[2].replace("\\", "/").split("/")[-1]
    rooms, room = {}, []
    for line in body.split("\n"):
        line = line.strip()
        if line.startswith(";"): continue
        if m := re.match(r'Case +(".*")', line):
            room = [rooms.setdefault(n, {"doors": [], "items": []}) for n in re.findall(r'"([^"]+)"', m[1])]
        if m := re.search(r"CreateDoor\((.*)", line):
            a = split(m[1])
            pos = [number(a[n], "xyz"[n - 1]) for n in (1, 2, 3)]
            card = int(a[8]) if len(a) > 8 and re.fullmatch(r"-?\d+", a[8]) else 0
            if card > 0 and None not in pos:
                for r in room: r["doors"].append((card, [pos[0], pos[1], -pos[2]]))
        for m in re.finditer(r"CreateItem\((.*)", line):
            a = split(m[1])
            name, kind = a[0].strip('"'), a[1].strip('"')
            pos = [number(a[n], "xyz"[n - 2]) for n in (2, 3, 4)]
            if kind in KINDS:
                for r in room: r["items"].append((KINDS[kind], name, papers.get(name), None if None in pos else [pos[0], pos[1], -pos[2]]))
    return rooms


SKIP = {"Leaflet"}  # zeigt das Foto eines echten Kindes und Propaganda


def insert(text, start, extra):
    """Ergänzt den Eintrag, dessen Zeile so beginnt, und lässt den Rest der Datei, wie er ist."""
    lines = text.split("\n")
    hits = [n for n, l in enumerate(lines) if l.strip().startswith(start) and ('"model"' in l if extra[0] == "items" else '"doors"' not in l)]
    assert len(hits) == 1, (start, len(hits))
    line = lines[hits[0]]
    line = re.sub(r', "%s": .*?(?=, "|\}$|\},$)' % extra[0], "", line) if extra[0] == "card" else line
    lines[hits[0]] = line.replace(start, start + f', "{extra[0]}": ' + json.dumps(extra[1], ensure_ascii=False), 1)
    return "\n".join(lines)


def main():
    path = Path("tools/rooms.json")
    text = path.read_text()
    plan = json.loads(text)
    folder = Path(sys.argv[1])
    found = {k.lower(): v for k, v in original(folder).items()}
    names = {}
    ini = (folder / "Data/rooms.ini").read_text("latin1").replace("\r", "")
    for m in re.finditer(r"\[([^\]]+)\][^\[]*?mesh path=GFX\\map\\([\w-]+)\.rmesh", ini):
        names.setdefault(m[2].lower(), []).append(m[1].lower())
    seen = set()
    for r in plan["rooms"]:
        if r["model"] in seen: continue
        seen.add(r["model"])
        items = []
        for n in names.get(r["model"].lower(), []):
            for card, pos in found.get(n, {"doors": []})["doors"]:
                for d in plan["doors"]:
                    if d["room"] == r["name"] and sum((a - b) ** 2 for a, b in zip(d["pos"], pos)) < .01 and not d.get("locked") and "card" not in d:
                        text = insert(text, f'{{"name": "{d["name"]}", "room": "{r["name"]}"', ("card", card))
            for kind, name, page, pos in found.get(n, {"items": []})["items"]:
                if name in SKIP or pos is None or page == "sn.it": continue
                item = {"kind": kind, "pos": [round(p, 3) for p in pos]}
                if page: item |= {"name": name, "page": Path(page).stem.lower()}
                items.append(item)
        if items and "items" not in r:
            text = insert(text, f'{{"name": "{r["name"]}"', ("items", items))
    json.loads(text)
    path.write_text(text)


main()
