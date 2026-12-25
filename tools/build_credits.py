"""Erzeugt Content/UI/Credits.kui aus CREDITS.txt. Überschriften beginnen dort
mit einem Stern, nach dem Schrägstrich steht das Schlusswort.
Aufruf: python3 -I tools/build_credits.py"""
from html import escape
from pathlib import Path

PORT = ["*Portierung auf die Kaiju Engine", "DaVyze", "Claude (Anthropic)", "",
        "*Kaiju Engine (MIT-Lizenz)", "Brent Farris", "",
        "*SCP – Containment Breach, das Original", "Lizenz: Creative Commons BY-SA 3.0", ""]

rows = []
paragraph = []


def flush():
    if paragraph:
        rows.append(f'<p key="p{len(rows)}">{escape(" ".join(paragraph), quote=False)}</p>')
        paragraph.clear()


text = Path("CREDITS.txt").read_text("utf-8-sig").splitlines()
names = True
for line in PORT + text:
    line = " ".join(line.split())
    if line == "/":
        names = False
        flush()
        rows.append(f'<h2 key="h{len(rows)}">Schlusswort zum Original</h2>')
    elif line.startswith("*"):
        flush()
        rows.append(f'<h2 key="h{len(rows)}">{escape(line[1:], quote=False)}</h2>')
    elif not line:
        flush()
    elif names and not (paragraph and line.startswith(("by ", "author "))) and "based on" not in line:
        flush()
        paragraph.append(line)
        flush()
    else:
        paragraph.append(line)
flush()

Path("Content/UI/Credits.kui").write_text(f'''<kui version="1">
  <action name="back"/>
  <style src="01a2a80c-3213-7ea5-9301-92ac5ba47476"></style>
  <style>
    body {{ background-color: #050505; }}
    .roll {{ width: 900px; height: 440px; overflow-y: scroll; margin: 0 0 18px 0; }}
    .section {{ display: block; width: 900px; height: 36px; font-size: 26px; color: #c9b458; margin: 0 0 6px 0; }}
    h2 {{ font-size: 26px; color: #e6e6e6; margin: 36px 0 10px 0; }}
    .roll p {{ font-size: 18px; color: #a8a8a8; margin: 0 0 6px 0; }}
  </style>
  <body key="root">
    <div key="panel" class="panel">
      <h1 key="title">Credits</h1>
      <label key="section" class="section" bind="section"> </label>
      <div key="roll" class="roll" bind="roll">
        {(chr(10) + "        ").join(rows)}
      </div>
      <button key="back" onclick="back">Zurück</button>
    </div>
  </body>
</kui>
''')
