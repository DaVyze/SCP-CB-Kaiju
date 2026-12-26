-- Belebt das Bild eines Überwachungsmonitors: Rauschen, ein wandernder heller Balken,
-- seltene Störungen und ein blinkendes Feld. Die Regler lassen sich danach im Material
-- Studio ändern. Aufruf: tools/build_materials.sh
-- box: blinkendes Feld im Bild {links, oben, rechts, unten} von 0 bis 1, blink: Sekunden je Blinken,
-- below: wie weit darunter das Bild leer ist
local p = kaiju.params()
local d = kaiju.material.open{path=p.path}
for _, n in ipairs(kaiju.material.graph{}.nodes) do
  if n.id == 'phase' then return 'schon belebt' end
end
local nodes, count = {}, 0
local function add(id, op, args, more)
  local n = {id=id, op=op, args=args, position={1700 + (count % 10) * 236, math.floor(count / 10) * 160}}
  for k, v in pairs(more or {}) do n[k] = v end
  nodes[#nodes + 1], count = n, count + 1
  return id
end
local function num(value) return add('n' .. count, 'const', nil, {type='float', value={value}}) end
local function f(op, ...) return add(op .. count, op, select('#', ...) > 0 and {...} or nil) end
-- Zufallszahl von 0 bis 1, für jede ganze Zahl eine andere
local function random(x) return f('fract', f('mul', f('sin', f('mul', x, num(12.9898))), num(4375.85))) end
local function between(low, x, high) return f('mul', f('step', num(low), x), f('step', x, num(high))) end
for _, id in ipairs{'phase', 'noise', 'bar', 'glitch'} do add(id, 'param', nil, {ref=id}) end

local u, v, time = f('x', 'uv'), f('y', 'uv'), f('add', f('time'), f('mul', 'phase', num(97)))
local picture = random(f('floor', f('mul', time, num(20)))) -- 20 Bilder je Sekunde

-- Störung: In manchen Abschnitten verrutschen kurz ganze Streifen des Bildes.
local part = f('div', time, num(1.7))
local upset = f('mul', f('step', random(f('floor', part)), 'glitch'), f('step', f('fract', part), num(0.18)))
local strip = random(f('add', f('floor', f('mul', v, num(22))), f('mul', picture, num(50))))
local shift = f('mul', f('mul', f('sub', strip, num(0.5)), num(0.16)), upset)
local wobble = f('mul', f('sub', f('noise', f('make_uv', f('mul', v, num(30)), f('mul', time, num(7)))), num(0.5)), num(0.004))

-- Das Feld blinkt, zum Beispiel der Punkt vor REC. Solange es aus ist, zeigt es die
-- leere Stelle darunter.
local b = p.box
local off = f('mul', f('mul', between(b[1], u, b[3]), between(b[2], v, b[4])), f('step', f('fract', f('div', time, num(p.blink))), num(0.4)))
local image = f('sample', 'emissiveMap', 'linear',
  f('make_uv', f('add', u, f('add', shift, wobble)), f('add', v, f('mul', off, num(p.below)))))

-- Balken, Körnung und leichtes Flackern
local way = f('fract', f('add', v, f('mul', time, num(-0.11))))
local band = f('mul', f('smoothstep', num(0), num(0.1), way), f('one_minus', f('smoothstep', num(0.1), num(0.28), way)))
local grain = f('noise', f('make_uv', f('add', f('mul', u, num(190)), f('mul', picture, num(91))), f('add', f('mul', v, num(150)), f('mul', picture, num(57)))))
local rough = f('mul', f('sub', grain, num(0.5)), f('mul', f('add', 'noise', f('mul', upset, num(0.8))), num(2)))
local light = f('mul', f('add', num(1), rough), f('add', num(1), f('mul', band, 'bar')))
light = f('mul', light, f('sub', num(1), f('mul', f('noise', f('make_uv', f('mul', time, num(9)), 'phase')), num(0.08))))
local haze = f('mul', f('add', f('mul', grain, 'noise'), f('mul', band, 'bar')), num(0.02))
local result = f('add', f('mul', image, f('max', light, num(0))), f('color', haze, haze, haze))

local function param(id, label, default, low, high, text)
  return {op='parameter.add', parameter={id=id, type='float', label=label, default={default}, range={low, high}, description=text}}
end
local edits = {
  param('phase', 'Versatz', 0, 0, 1, 'Verschiebt den Ablauf, damit nicht alle Monitore gleich laufen. Setzt game.Monitor.'),
  param('noise', 'Rauschen', 0.3, 0, 1, 'Stärke der Körnung.'),
  param('bar', 'Balken', 0.35, 0, 1, 'Wie hell der wandernde Balken ist.'),
  param('glitch', 'Störungen', 0.12, 0, 1, 'Wie oft das Bild verrutscht: 0 nie, 1 alle 1,7 Sekunden.'),
}
for _, n in ipairs(nodes) do edits[#edits + 1] = {op='node.add', node=n} end
edits[#edits + 1] = {op='connect', target='radiance', pin='a', source=result}
kaiju.material.patch{revision=d.revision, edits=edits}
local check = kaiju.material.validate{}
assert(check.valid, 'Bildschirm ist ungültig')
return kaiju.material.save{}
