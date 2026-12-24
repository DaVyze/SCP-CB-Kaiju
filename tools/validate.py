"""Wertet `kaiju validate` aus. Aufruf: tools/validate.sh
Erlaubt ist nur, dass die Materialien aus tools/stock_materials.txt keinen
Graphen haben: Kaiju rechnet Raytracing-Schatten nur mit Standardmaterialien.
Jede andere Meldung lässt die Prüfung scheitern."""
import json
import sys
from pathlib import Path

report = json.load(sys.stdin)
allowed = set(Path("tools/stock_materials.txt").read_text().split())
excused = [i for i in report["issues"] if i["code"] == "material.noGraph" and i.get("path") in allowed]
rest = [i for i in report["issues"] if i not in excused]
stale = allowed - {i["path"] for i in excused}
for issue in rest:
    print("FEHLER:", json.dumps(issue, ensure_ascii=False))
for path in sorted(stale):
    print("FEHLER: Ausnahme nicht mehr nötig:", path)
print(f"{report['stages']} Stages, {report['entities']} Objekte, {report['editableMaterials']}/{report['materials']} "
      f"Materialien mit Graph, {len(excused)} erlaubte Ausnahmen, {len(rest)} Fehler")
if rest or stale or (not report["valid"] and not excused):
    sys.exit(1)
