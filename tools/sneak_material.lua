-- Legt den Kameraeffekt beim Schleichen an: Zum Rand hin wird das Bild dunkler
-- und unscharf. Die Regler lassen sich danach im Material Studio ändern.
-- Aufruf: tools/build_materials.sh
local nodes = {}
local function add(id, op, args, more)
  local n = {id=id, op=op, args=args, position={(#nodes % 12) * 236, math.floor(#nodes / 12) * 160}}
  for k, v in pairs(more or {}) do n[k] = v end
  nodes[#nodes + 1] = n
  return id
end
local function const(id, value) return add(id, 'const', nil, {type='float', value={value}}) end
for _, p in ipairs{'start', 'dark', 'blur'} do add(p, 'param', nil, {ref=p}) end

-- 'screen' (Bildkoordinate) und 'current' (Bildpunkt) bringt die Vorlage mit.
const('half', 0.5)
add('fromCentre', 'sub', {'screen', add('centre', 'make_uv', {'half', 'half'})})
add('offset', 'vec2', {add('offsetX', 'x', {'fromCentre'}), add('offsetY', 'y', {'fromCentre'})})
add('distance', 'length', {'offset'})
add('edge', 'smoothstep', {'start', const('corner', 0.71), 'distance'})
add('reach', 'mul', {'edge', 'blur'})
-- Zwei Ringe um jeden Bildpunkt, außen acht und innen vier Proben.
local sum = 'current'
local function ring(name, count, size, turn)
  for i = 1, count do
    local a = (i + turn) / count * 2 * math.pi
    local id = name .. i
    add(id .. 'Dir', 'make_uv', {const(id .. 'X', math.cos(a) * size * 9 / 16), const(id .. 'Y', math.sin(a) * size)})
    add(id .. 'Shift', 'mul', {id .. 'Dir', 'reach'})
    add(id .. 'UV', 'add', {'screen', id .. 'Shift'})
    add(id, 'previous_pass', {id .. 'UV'})
    sum = add(id .. 'Sum', 'add', {sum, id})
  end
end
ring('outer', 8, 1, 0)
ring('inner', 4, 0.5, 0.5)
add('soft', 'mul', {sum, const('share', 1 / 13)})
add('shade', 'mul', {'edge', 'dark'})
add('light', 'one_minus', {'shade'})
add('result', 'mul', {'soft', 'light'})

local function param(id, label, default, low, high, text)
  return {id=id, type='float', label=label, default={default}, range={low, high}, description=text}
end
local edits = {{op='settings', settings={name='Schleichen'}}}
for _, r in ipairs{
  param('start', 'Beginn', 0.25, 0, 0.7, 'Abstand von der Bildmitte, ab dem der Rand beginnt. 0,5 ist der obere Bildrand.'),
  param('dark', 'Dunkelheit', 0.85, 0, 1, 'Wie dunkel die Ecken werden.'),
  param('blur', 'Unschärfe', 0.012, 0, 0.05, 'Wie weit das Bild in den Ecken verwischt, als Teil der Bildhöhe.'),
} do edits[#edits + 1] = {op='parameter.add', parameter=r} end
for _, n in ipairs(nodes) do edits[#edits + 1] = {op='node.add', node=n} end
edits[#edits + 1] = {op='connect', target='@output', pin='color', source='result'}
local d = kaiju.material.open{preset='camera-effect'}
kaiju.material.patch{revision=d.revision, edits=edits}
local v = kaiju.material.validate{}
assert(v.valid, 'Kameraeffekt ist ungültig')
return kaiju.material.save{path='Content/Materials/sneak_edge.material'}
