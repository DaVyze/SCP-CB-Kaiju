"""Stellt die deckenden Raummaterialien auf Kaijus Standardmaterial um. Nur damit
rechnet Kaiju Raytracing-Schatten, Materialien aus dem Material Studio lässt es
aus. Glas, Bildschirme, Glühbirnen und Lampenkabel bleiben, wie sie sind. Metall und Rauheit stehen danach in der Textur
room_orm.png. Werte an der Fläche in der Stage (MeRoEmAo, VertColors) gehen
nicht: Damit scheitert "kaiju build --release" bei Materialien des Projekts."""
import json
from pathlib import Path

# Was room_orm.png und das Standardmaterial zusammen ergeben.
WANT = {"tint": [1, 1, 1], "opacity": [1], "metallic": [0], "roughness": [0.8], "emissive": [1], "occlusion": [1]}
orm = json.loads(Path("Content/Textures/.kaiju.json").read_text())["files"]["room_orm.png"]["id"]
stock = json.loads(Path("database/stock/pbr_opaque.material").read_text())
skinned = json.loads(Path("database/stock/pbr_skinned.material").read_text()) # für Figuren mit Knochen, das Material Studio kennt keine
for path in sorted(Path("Content/Materials").glob("room_*.material")):
    if path.stem.startswith(("room_lamp", "room_screen_")):  # brauchen keine Schatten
        continue
    data = json.loads(path.read_text())
    if "Studio" not in data or data["RenderPass"] != "opaque.renderpass":
        continue
    values = {p["id"]: p.get("default") for p in data["Studio"]["document"]["parameters"]}
    for key, want in WANT.items():
        if values[key] != want:
            raise SystemExit(f"{path}: {key} ist {values[key]}, möglich ist nur {want}")
    textures = {t["Label"]: t["Texture"] for t in data["Textures"]}
    if textures["ormMap"] != "pbr_default_metallic_roughness.png":
        raise SystemExit(f"{path}: eigene ormMap wird noch nicht übernommen")
    textures["ormMap"] = orm
    new = json.loads(json.dumps(skinned if path.stem.startswith("room_figure_") else stock)) | {"Name": path.stem}
    for slot, label in zip(new["Textures"], ("baseMap", "normalMap", "ormMap", "emissiveMap")):
        slot["Texture"] = textures[label]
    path.write_text(json.dumps(new, indent=2) + "\n")
    print("Standardmaterial:", path)
