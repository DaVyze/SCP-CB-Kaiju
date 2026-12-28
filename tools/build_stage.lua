-- Baut die Stage "Main" aus dem Bauplan tools/rooms.json oder "Intro" aus tools/intro.json und den Daten des Konverters. Aufruf: tools/build_stage.sh
local p = PLAN -- setzt tools/build_stage.sh davor
local s = kaiju.stage.current()

local function v(t) return vec3(t[1], t[2], t[3]) end
local function model(file, name, parent)
  return kaiju.assets.place_model{id='Content/Models/' .. file .. '.glb', name=name, parent=parent.id}
end

-- Kaiju dreht die Position von Kindern nicht mit, daher rechnet at() alles in
-- Weltkoordinaten um: q liegt x, y, z neben einem Ort, der um yaw gedreht ist.
local function at(pos, yaw, q)
  local sin, cos = math.sin(math.rad(yaw)), math.cos(math.rad(yaw))
  return vec3(pos[1] + q[1] * cos + q[3] * sin, pos[2] + q[2], pos[3] - q[1] * sin + q[3] * cos)
end

-- Einrichtung, gegen die man läuft. Lampen und Kleinkram bleiben ohne Kollision.
local SOLID = {cabinet_a=true, cabinet_b=true, crate1=true, crate2=true, crate3=true, officeseat_a=true}
local function box(low, high)
  local half, middle = {}, {}
  for k = 1, 3 do half[k], middle[k] = (high[k] - low[k]) / 2, (high[k] + low[k]) / 2 end
  return {Shape=0, BodyType=0, Extent=half, BoxOffset=middle}
end

-- Art 1 strahlt in alle Richtungen, 2 ist ein Kegel nach unten. Die Winkel der
-- Lampe reichen von 50 Grad (volle Stärke) bis 80 Grad (Rand des Schirms).
local function light(c, intensity, kind)
  return {Type=kind, Diffuse=c, Specular=c, Ambient={c[1] * 0.06, c[2] * 0.06, c[3] * 0.06}, Intensity=intensity,
    Constant=1, Linear=0.35, Quadratic=0.44, CastsShadows=true,
    Cutoff=math.cos(math.rad(50)), OuterCutoff=math.cos(math.rad(80))}
end
local function nearest(lights, pos)
  local best, least = {color={1, 1, 1}} -- manche Räume haben Lampen, aber kein Licht
  for _, l in ipairs(lights or {}) do
    local d = (l.pos[1] - pos[1]) ^ 2 + (l.pos[2] - pos[2]) ^ 2 + (l.pos[3] - pos[3]) ^ 2
    if not least or d < least then best, least = l, d end
  end
  return best
end
local function below(e, top)
  while e.parent ~= '' do
    if e.parent == top.id then return true end
    e = s:get(e.parent)
  end
  return false
end

-- Überwachungskamera aus zwei Teilen: Halter und geneigter Kopf, 8 cm darunter.
local function camera(name, parent, pos, yaw, c)
  local cam = s:create('entity', {name=name, parent=parent, worldPosition=pos, rotation=vec3(0, yaw, 0), scale=vec3(0.384, 0.384, 0.384),
    components={['game.SecurityCamera']={Swing=c.swing or 45}}})
  model('part_cambase', 'Halter', cam)
  local head = s:create('entity', {name='Kopf', parent=cam, worldPosition=vec3(pos.x, pos.y - 0.083, pos.z),
    rotation=vec3(-(c.pitch or 20), 0, 0), scale=vec3(6.667, 6.667, 6.667)})
  model('part_camhead', 'Mesh', head)
end

local rooms = {}
for _, r in ipairs(p.rooms) do
  r.data.models = r.data.models or {}
  rooms[r.name] = r
  local root = s:create('entity', {name=r.name, position=v(r.pos), rotation=vec3(0, r.yaw, 0)})
  r.id = root.id
  -- Für die Zufallskarten: game.RoomTemplate sagt, wo der Raum stehen darf und was er belegt.
  local sections = {}
  for _, n in ipairs(r.sections or {}) do sections[n] = true end
  root.components = not p.intro and {['game.RoomTemplate']={Shape=r.shape or 'straight', Labs=sections[1] or false, Tunnels=sections[2] or false,
    Offices=sections[3] or false, Once=r.once or false, Weight=r.weight or 0, Gate=r.gate or 0, Fixed=r.fixed or false,
    Attached=r.attached and assert(rooms[r.attached], 'erst ' .. r.attached).id or nil, Space=r.space}} or {}
  model(r.model, r.name .. '_Raum', root)
  if r.exit then -- wer hier ankommt, hat gewonnen
    local a, b = r.exit.min, r.exit.max
    s:create('entity', {name='Ziel_' .. r.exit.gate:gsub(' ', '_'), parent=root,
      worldPosition=at(r.pos, r.yaw, {(a[1] + b[1]) / 2, (a[2] + b[2]) / 2, (a[3] + b[3]) / 2}),
      components={['game.Exit']={Gate=r.exit.gate, Size=vec3(b[1] - a[1], b[2] - a[2], b[3] - a[3])}}})
  end
  -- Der Name "...Metal" sagt der Komponente Footsteps, wie der Boden klingt.
  for name, file in pairs{Collision='_col', CollisionMetal=r.metal and '_col_metal' or nil} do
    s:create('entity', {name=r.name .. '_' .. name, parent=root, components={rigidbody={
      Shape=5, BodyType=0, AssetKey='Content/Models/' .. r.model .. file .. '.glb'}}})
  end

  -- Wege von SCP-173. Fünf Räume haben im Original keine Wegpunkte, dort reicht die Mitte.
  local ways = r.data.waypoints and #r.data.waypoints > 0 and r.data.waypoints or {{0, 0.25, 0}}
  for _, pos in ipairs(r.ways or {}) do ways[#ways + 1] = pos end -- wo die des Originals nicht um die Ecke reichen
  for i, pos in ipairs(ways) do
    s:create('entity', {name=string.format('%s_Weg_%02d', r.name, i), parent=root, worldPosition=at(r.pos, r.yaw, pos),
      components={['game.Waypoint']={}}})
  end

  -- Lichter: Ort und Farbe aus dem Original, Stärke und Abfall neu abgestimmt.
  -- "keep" nennt die Lichter ohne Hängelampe, alle anderen ersetzen die Lampen.
  -- Manche liegen im Original über der Decke, "drop" holt sie in den Raum.
  for _, i in ipairs(r.keep or {}) do
    local l = r.data.lights[i + 1]
    s:create('light', {name=string.format('%s_Light_%02d', r.name, i), parent=root,
      worldPosition=at(r.pos, r.yaw, {l.pos[1], l.pos[2] - (r.drop or 0), l.pos[3]}),
      fields=light(l.color, l.intensity * (l.pos[2] < -10 and r.deep or r.light), 1)})
  end

  -- Die Einbauleuchten sitzen in der Raumgeometrie. Leuchtglas und Licht
  -- gehören zusammen, mit einem kleinen Abstand zur Decke für die Schatten.
  for _, lamp in ipairs(r.downlights or {}) do
    local fixture = s:create('entity', {name='Deckenleuchte_' .. lamp.name, parent=root,
      worldPosition=at(r.pos, r.yaw, lamp.pos)})
    local radius = lamp.radius or 0.023
    s:create('sphere', {name='Glas', parent=fixture, position=vec3(0, -0.002, 0),
      scale=vec3(radius, 0.012, radius), material='Content/Materials/room_lampbulb.material'})
    s:create('sphere', {name='Lichtschein', parent=fixture, position=vec3(0, -0.01, 0),
      scale=vec3(0.23, 0.23, 0.23), material='Content/Materials/room_lamp_glow.material'})
    s:create('light', {name='Licht', parent=fixture, position=vec3(0, -0.07, 0),
      fields=light({1, 1, 1}, lamp.power, 1)})
  end

  -- Streulicht vom Boden, das Kaiju nicht selbst rechnet: schwach, ohne Schatten.
  -- Nur im hohen Vorraum: Kaiju zeichnet höchstens 20 Lichter, mehr davon ließen
  -- an der Kreuzung die Lampen der Nachbarräume ausfallen.
  for i, pos in ipairs(r.bounce or {}) do
    local lamps = {}
    for _, m in ipairs(r.data.models) do
      if m.file == 'lamp2.x' then lamps[#lamps + 1] = m end
    end
    local fields = light(nearest(r.data.lights, nearest(lamps, pos).pos).color, r.lamp * p.bounce, 1)
    fields.CastsShadows = false
    s:create('light', {name=string.format('%s_Streulicht_%d', r.name, i), parent=root, worldPosition=at(r.pos, r.yaw, pos), fields=fields})
  end

  -- Schwarze Platten hinter Deckenfenstern und Lücken, sonst sieht man Kaijus Himmel.
  for i, b in ipairs(r.backdrops or {}) do
    s:create('cube', {name=r.name .. '_Schwarz_' .. i, parent=root, worldPosition=at(r.pos, r.yaw, b.pos),
      scale=v(b.size), material='Content/Materials/void.material'})
  end

  -- Hängelampen, die das Original weglässt.
  for _, pos in ipairs(r.lamps or {}) do
    r.data.models[#r.data.models + 1] = {file='lamp2.x', pos=pos, rot={0, 0, 0}, scale={1, 1, 1}}
  end
  for i, m in ipairs(r.data.models or {}) do
    local file = m.file:gsub('%.%w+$', ''):lower()
    local prop = s:create('entity', {name=string.format('%s_Prop_%02d_%s', r.name, i - 1, file), parent=root,
      worldPosition=at(r.pos, r.yaw, m.pos), rotation=v(m.rot), scale=v(m.scale),
      components=SOLID[file] and {rigidbody=box(m.low, m.high)} or nil})
    model('prop_' .. file, 'Mesh', prop)
    if file == 'lamp2' then
      -- Die Lampe leuchtet selbst: ein Strahler nach unten, knapp unter der Birne.
      local color = nearest(r.data.lights, m.pos).color
      s:create('light', {name='Licht', parent=prop, worldPosition=at(r.pos, r.yaw, {m.pos[1], m.pos[2] + 0.025, m.pos[3]}),
        fields=light(color, r.lamp, 2)})
      if p.intro then
        for _, e in ipairs(s:find('*office_lamps_dif')) do
          if below(e, prop) then e.material = 'Content/Materials/room_lamp_reflector.material' end
        end
      end
      if color[2] < 0.5 then
        for _, e in ipairs(s:find('*lampbulb*')) do
          if below(e, prop) then e.material = 'Content/Materials/room_lampbulb_red.material' end
        end
      end
    end
  end

  -- Teile, die das Original erst im Code in den Raum stellt.
  for _, x in ipairs(r.extras or {}) do
    local e = s:create('entity', {name=r.name .. '_' .. x.name, parent=root, worldPosition=at(r.pos, r.yaw, x.pos),
      rotation=vec3(x.pitch or 0, x.yaw or 0, 0), scale=type(x.scale) == 'table' and v(x.scale) or vec3(x.scale or 1, x.scale or 1, x.scale or 1),
      components=x.fan and {['game.Fan']={}} or x.solid and {rigidbody={Shape=5, BodyType=0, AssetKey='Content/Models/' .. x.model .. '_col.glb'}} or nil})
    if not x.hidden then model(x.model, x.fan and 'Rotor' or 'Mesh', e) end
    for _, name in ipairs(x.fan and {'On', 'Off', 'Loop'} or {}) do
      s:create('sound', {name=name, parent=e, worldPosition=at(r.pos, r.yaw, x.pos), fields={
        SoundId='Content/Sounds/Fan' .. name .. '.wav', Trigger=name, Volume=1}})
    end
  end

  -- Fluter: Gehäuse, Leuchtfläche und Kegel. "tilt" zählt ab senkrecht nach unten,
  -- mit "swing" schwenkt der Fluter wie eine Überwachungskamera hin und her.
  for i, f in ipairs(r.floods or {}) do
    local a, size = math.rad(f.tilt), f.size or 1
    -- Bei Deckenmontage liegt die Oberkante des geneigten Gehäuses am Sturz.
    local pos = at(r.pos, r.yaw, f.pos)
    if f.ceiling then
      local height = size * (0.05 * math.abs(math.cos(a)) + 0.11 * math.abs(math.sin(a)))
      pos = vec3(pos.x, pos.y - height, pos.z)
    end
    local head = s:create('entity', {name=r.name .. '_Fluter_' .. i, parent=root, worldPosition=pos,
      rotation=vec3(0, f.yaw, 0), components=f.swing and {['game.SecurityCamera']={Swing=f.swing}} or nil})
    -- Kaiju speichert die Abstände der Kinder entlang der Weltachsen.
    local function offset(d)
      if not f.ceiling then return vec3(0, -d * size, 0) end
      return at({0, 0, 0}, r.yaw + f.yaw, {0, -d * size * math.cos(a), -d * size * math.sin(a)})
    end
    local tilted = s:create('entity', {name='Kopf', parent=head, rotation=vec3(f.tilt, 0, 0)})
    local function part(name, d, sx, sy, sz, material)
      s:create('cube', {name=name, parent=tilted, position=offset(d),
        scale=vec3(sx * size, sy * size, sz * size), material='Content/Materials/' .. material .. '.material'})
    end
    part('Gehaeuse', 0, 0.34, 0.1, 0.22, 'room_metal_darker')
    part('Glas', 0.052, 0.3, 0.01, 0.18, 'room_lampbulb')
    local fields = light(f.color or {1, 0.93, 0.8}, f.power or 5, 2)
    fields.Linear, fields.Quadratic = f.linear or 0.1, f.quadratic or 0.05
    fields.Cutoff, fields.OuterCutoff = math.cos(math.rad((f.angle or 60) * 0.6)), math.cos(math.rad(f.angle or 60))
    local lamp = s:create('light', {name='Licht', parent=tilted, position=offset(0.08), fields=fields})
    lamp.components = {['game.AimedLight']={}} -- Kaiju richtet Strahler sonst senkrecht nach unten
  end

  -- Mondlicht für Orte unter freiem Himmel, geht mit seinem Lichtbereich aus.
  if r.moon then
    s:create('entity', {name=r.name .. '_Mond', parent=root, worldPosition=at(r.pos, r.yaw, r.moon.pos),
      rotation=vec3(r.moon.tilt, r.moon.yaw, 0), components={['game.Moonlight']={Zone=r.moon.zone, Intensity=r.moon.power}}})
  end

  -- Unsichtbare Sperren, Maße sind die halben Kanten.
  for i, b in ipairs(r.blocks or {}) do
    s:create('entity', {name=r.name .. '_Sperre_' .. i, parent=root, worldPosition=at(r.pos, r.yaw, b.pos),
      components={rigidbody={Shape=0, BodyType=0, Extent=b.half}}})
  end

  -- Monitore, das Bild sitzt als leuchtende Fläche davor.
  for i, m in ipairs(r.monitors or {}) do
    local e = s:create('entity', {name=string.format('%s_Monitor_%02d', r.name, i - 1), parent=root, worldPosition=at(r.pos, r.yaw, m.pos),
      rotation=vec3(0, m.yaw, 0), scale=vec3(1.8, 1.8, 1.8)})
    model('part_monitor', 'Mesh', e)
    local front = at(m.pos, m.yaw, {0, 0, 0.008})
    model('screen_' .. m.screen, 'Mesh', s:create('entity', {name='Bild', parent=e, components={['game.Monitor']={}}, worldPosition=at(r.pos, r.yaw, {front.x, front.y, front.z}),
      scale=vec3(0.305, 0.206, 1)}))
  end
  for i, c in ipairs(r.cameras or {}) do
    camera(r.name .. '_Kamera_' .. i, root, at(r.pos, r.yaw, c.pos), c.yaw, c)
  end
  if r.loop then
    s:create('entity', {name=r.name .. '_Schleife', parent=root, worldPosition=at(r.pos, r.yaw, {0, 1, 0}),
      components={['game.LoopCorridor']={Length=r.loop}}})
  end

  local sounds = {[1]='rumble', [2]='lowdrone', [3]='pulsing', [4]='ventilation', [5]='drip', [6]='Alarm', [7]='895', [8]='fuelpump'} -- Nummern aus Data/rooms.ini
  for i, a in ipairs(r.data.sounds or {}) do
    s:create('sound', {name=string.format('%s_Ambience_%02d', r.name, i - 1), parent=root,
      worldPosition=at(r.pos, r.yaw, a.pos), fields={
      SoundId='Content/Sounds/' .. assert(sounds[a.id], 'Umgebungston ' .. a.id .. ' fehlt') .. '.wav',
      Loop=true, Volume=0.8, Radius=a.range}})
  end
end

-- Türen: ein Rahmen, zwei Flügel Rücken an Rücken und ein Knopf auf jeder Seite,
-- Maße aus CreateDoor. Die Flügel stehen hier geschlossen, game.Door bewegt sie.
-- Die Art legt Flügel, Kollision und Bewegung fest.
local HALF = 156 / 256
local KINDS = {
  normal={leaves={'door_leaf', 'door_leaf'}, frame=true, gap=1 / 32, half={102 / 256, HALF, 8 / 256}, middle={0, HALF, 0}},
  elevator={leaves={'door_elevator_leaf', 'door_elevator_leaf'}, frame=true, gap=0, half={0.1875, HALF, 0.055}, middle={0.1875, HALF, 0},
    fields={Travel=0.354, Sounds='Elevator'}},
  gate={leaves={'door_gate_left', 'door_gate_right'}, unturned=true, gap=0, half={0.478, 0.63, 0.1}, middle={0.478, 0.63, 0},
    fields={Travel=0.796, Seconds=3.2, Width=1.6, Depth=0.2, Sounds='Big'}},
  cell={leaves={'door_cell'}, gap=0, half={102 / 256, HALF, 4 / 256}, middle={0, HALF, 0}, fields={Depth=0.0625}}, -- nur ein Flügel
  heavy={leaves={'part_heavydoor1', 'part_heavydoor2'}, frame=true, gap=0, half={0.375, HALF, 0.05}, middle={0, HALF, 0},
    fields={Travel=0.67}},
}
for side, x in pairs(p.cells and {nord=p.cells.x, sued=p.cells.x} or {}) do -- die übrigen Zellen bleiben zu
  for n, px in ipairs(x) do
    if not (side == 'sued' and px == -16) then
      p.doors[#p.doors + 1] = {name='Zelle_' .. side .. '_' .. n, room=p.start.room, pos={px, 0, p.cells[side][1]}, yaw=p.cells[side][2], kind='cell', locked=true, buttons={}}
    end
  end
end
local doors = {}
for _, d in ipairs(p.doors) do
  local r = assert(rooms[d.room], d.room)
  local pos, yaw = at(r.pos, r.yaw, d.pos), r.yaw + d.yaw
  local here = {pos.x, pos.y, pos.z}
  local door = s:create('entity', {name='Door_' .. d.name, position=pos, rotation=vec3(0, yaw, 0)})
  doors[d.name] = door
  local kind = KINDS[d.kind or 'normal']
  if kind.frame and d.frame ~= false then
    -- Etwas größer als im Original, sonst flackert er mit Flächen des Raums (tools/check_frames.py).
    model('door_frame', 'Mesh', s:create('entity', {name='Frame', parent=door, worldPosition=pos, scale=vec3(p.frameScale[1], p.frameScale[2], p.frameScale[3])}))
  end
  for n = 1, d.leaves or #kind.leaves do
    local side = n == 1 and 1 or -1
    local leaf = s:create('entity', {name='Leaf' .. n, parent=door, worldPosition=at(here, yaw, {0, 0, -side * kind.gap}),
      rotation=vec3(0, n == 1 and 0 or 180, 0),
      components={rigidbody={Shape=0, BodyType=1, Extent=kind.half, BoxOffset=kind.middle}}})
    if kind.unturned and n == 2 then -- schon als rechter Flügel gebaut
      leaf = s:create('entity', {name='Gegendrehung', parent=leaf, rotation=vec3(0, 180, 0)})
    end
    model(kind.leaves[n], 'Mesh', leaf)
  end
  local depth = d.buttonDepth or 0.1
  for n, b in ipairs(d.buttons or {{}, {}}) do
    local side = n == 1 and 1 or -1
    local button = s:create('entity', {name='Button' .. n, parent=door,
      worldPosition=b.pos and at(r.pos, r.yaw, b.pos) or at(here, yaw, {side * 0.6, 0.7, side * depth}),
      rotation=vec3(0, b.yaw and b.yaw - d.yaw or (n == 1 and 0 or 180), 0)})
    if b.lever then
      -- Statt eines Knopfs ein Hebel: game.Door dreht den Griff "Handle".
      local size = vec3(10.24, 10.24, 10.24)
      model('part_leverbase', 'Mesh', s:create('entity', {name='Base', parent=button, scale=size}))
      model('part_leverhandle', 'Mesh', s:create('entity', {name='Handle', parent=button, scale=size, rotation=vec3(0, 180, 0)}))
    elseif d.keycard or d.card then
      -- Kartenleser: ein rotes Lämpchen zeigt, dass gesperrt ist, und macht ihn im Dunkeln sichtbar.
      model('door_card_reader', 'Mesh', button)
      local reader = b.pos and at(r.pos, r.yaw, b.pos) or at(here, yaw, {side * 0.6, 0.7, side * depth})
      local turn = b.yaw and r.yaw + b.yaw or yaw + (n == 1 and 0 or 180)
      local function near(q) return at({reader.x, reader.y, reader.z}, turn, q) end
      s:create('cube', {name='Lampe', parent=button, worldPosition=near({0, 0.115, 0.03}), scale=vec3(0.03, 0.012, 0.012),
        material='Content/Materials/room_lampbulb_red.material'})
      if d.keycard then -- die vielen anderen bleiben ohne Licht, Kaiju zeichnet höchstens 20
        local fields = light({1, 0.08, 0.05}, 0.6, 1)
        fields.CastsShadows = false
        s:create('light', {name='Schein', parent=button, worldPosition=near({0, 0.12, 0.15}), fields=fields})
      end
    else
      model('door_button', 'Mesh', button)
    end
  end
end
for _, d in ipairs(p.doors) do
  local fields = {Open=d.open or false, Locked=d.locked or false, Keycard=d.keycard or false, Card=d.card or 0,
    StaysOpen=d.staysOpen or 0, Linked=d.linked and doors[d.linked].id or nil}
  for key, value in pairs(KINDS[d.kind or 'normal'].fields or {}) do fields[key] = value end
  local x, z = math.abs(d.pos[1]), math.abs(d.pos[3])
  local edge = d.pos[2] == 0 and (x < 0.05 and math.abs(z - 4) < 0.05 or z < 0.05 and math.abs(x - 4) < 0.05)
  local border = edge and not (d.locked or d.linked or d.buttons or rooms[d.room].attached)
  doors[d.name].components = {['game.Door']=fields,
    ['game.RoomPart']={Room=rooms[d.room].id, Border=border, Tunnels=border and d.kind == 'heavy'}}
end

-- Aufzüge verbinden zwei Türen. Cabin1 und Cabin2 liegen in der Mitte der Kabinenböden.
for _, e in ipairs(p.elevators or {}) do
  local r = rooms[e.room]
  local lift = s:create('entity', {name='Elevator_' .. e.name, position=at(r.pos, r.yaw, e.cabins[1]),
    components={['game.Elevator']={Door1=doors[e.doors[1]].id, Door2=doors[e.doors[2]].id}, ['game.RoomPart']={Room=r.id}}})
  for n, pos in ipairs(e.cabins) do s:create('entity', {name='Cabin' .. n, parent=lift, worldPosition=at(r.pos, r.yaw, pos)}) end
  for _, name in ipairs{'Move', 'Beep'} do
    s:create('sound', {name=name, parent=lift, fields={SoundId='Content/Sounds/Elevator' .. name .. '.wav', Trigger=name, Volume=1}})
  end
end

-- Gegenstände: flache Kästen mit Bild. Sie gehören zu ihrem Raum, stehen aber für sich, weil der Spieler sie mitnimmt.
-- game.Item lässt sie beim Start auf den Boden oder Tisch darunter fallen.
local pictures = {}
for _, a in ipairs(kaiju.assets.list('*')) do
  local file = a.path:match('^Content/Textures/(.+)%.%w+$')
  if file then pictures[file] = a.id end
end
local ITEMS = {
  Paper={size={0.13, 0.002, 0.18}, look='item_paper'}, PlayingCard={size={0.08, 0.002, 0.05}, look='item_card_play'},
  Eyedrops={size={0.075, 0.032, 0.032}, look='item_eyedrops'}, FineEyedrops={size={0.09, 0.04, 0.04}, look='item_eyedrops'},
}
for n = 1, 5 do ITEMS['Card' .. n] = {size={0.08, 0.004, 0.05}, look='item_card_' .. n} end
local function item(name, room, i, spare)
  local kind = assert(ITEMS[i.kind], i.kind)
  s:create('cube', {name=name, position=at(room.pos, room.yaw, i.pos), rotation=vec3(0, room.yaw + (i.yaw or 0), 0), scale=v(kind.size),
    material='Content/Materials/' .. kind.look .. '.material', components={
      ['game.Item']={Kind=i.kind, Title=i.name or '', Page=i.page and assert(pictures['page_' .. i.page], i.page) or nil,
        Icon=assert(pictures[kind.look], kind.look), Spare=spare or false},
      ['game.RoomPart']={Room=room.id}}})
end
local function figure(f, room, fields)
  local pos = at(room.pos, room.yaw, f.pos)
  local file = 'Content/Models/figure_' .. (f.look == 'guard' and 'guard' or 'staff') .. '.glb'
  local e = s:create('entity', {name=f.name, position=pos, rotation=vec3(0, room.yaw + f.yaw, 0)})
  -- Die Modelle des Originals schauen nach hinten.
  model(file:match('(figure_%w+)%.glb'), 'Mesh', s:create('entity', {name='Koerper', parent=e, rotation=vec3(0, 180, 0)}))
  for _, part in ipairs(s:find('*material_figure*')) do
    if below(part, e) then
      part.material = 'Content/Materials/room_figure_' .. f.look .. '.material'
      fields.Mesh = part.mesh:match('^[^#]+') -- das Modell hat nur dieses eine
    end
  end
  assert(fields.Mesh, f.name .. ' hat kein Modell')
  e.components = {['game.Figure']=fields, ['game.Aftermath']=f.aftermath and {} or nil}
  return e
end
for _, r in ipairs(p.rooms) do
  for n, i in ipairs(r.items or {}) do
    i.yaw = i.yaw or (n * 67 + #r.name * 31) % 90 - 45 -- liegen nicht alle gerade
    item(string.format('%s_%s_%d', r.name, i.kind, n), r, i)
  end
end

-- SCP-914: Schlüssel und Regler gehören zum Raum, die Maschine verbindet sie mit den Kabinen.
if p.refiner then
  local m = p.refiner
  local r = rooms[m.room]
  local machine = s:create('entity', {name='SCP914_Maschine', position=at(r.pos, r.yaw, {0, 0.8, -1.4}), components={
    ['game.Refiner']={Key=s:find(m.room .. '_' .. m.key)[1].id, Knob=s:find(m.room .. '_' .. m.knob)[1].id, DoorIn=doors[m.doorIn].id, DoorOut=doors[m.doorOut].id},
    ['game.RoomPart']={Room=r.id}}})
  for name, pos in pairs{Input=m.input, Output=m.output} do
    s:create('entity', {name=name, parent=machine, worldPosition=at(r.pos, r.yaw, pos)})
  end
  for _, name in ipairs{'Refining', 'DoorOpen', 'DoorClose', 'PlayerUse', 'PlayerDeath'} do
    s:create('sound', {name=name, parent=machine, fields={SoundId='Content/Sounds/914' .. name .. '.wav', Trigger=name, Volume=1}})
  end
  for _, kind in ipairs{'Card2', 'Card3', 'Card4', 'Card5', 'PlayingCard', 'FineEyedrops'} do
    for n = 1, m.spares[kind] do item('SCP914_Vorrat_' .. kind .. '_' .. n, r, {kind=kind, pos={m.output[1], 0.2 + n * 0.02, m.output[3]}}, true) end
  end
end

-- Lichtbereiche: Türen trennen sie, hinter geschlossenen Türen gehen die Lampen aus.
-- Ohne Angabe ist der ganze Raum ein Bereich.
local zones = s:create('entity', {name='ZoneLights', components={['game.ZoneLights']={}}})
for _, r in ipairs(p.rooms) do
  for _, z in ipairs(r.zones or {{name=r.name, min={-4, -0.2, -4}, max={4, 4, 4}}}) do
    local a, b = at(r.pos, r.yaw, z.min), at(r.pos, r.yaw, z.max)
    s:create('entity', {name='Zone_' .. z.name, parent=zones, position=vec3((a.x + b.x) / 2, (a.y + b.y) / 2, (a.z + b.z) / 2),
      components={['game.LightZone']={Zone=z.name, Room=r.id, Size=vec3(math.abs(a.x - b.x), math.abs(a.y - b.y), math.abs(a.z - b.z))}}})
  end
end

local start = rooms[p.start.room]
if p.breach then
local w = start.data.waypoints
local function floor(n, y) return at(start.pos, start.yaw, {w[n][1], y, w[n][3]}) end
-- SCP-173: schlichte Kapsel, bewusst ohne Ähnlichkeit zum Original. Wer sie ersetzt, tauscht nur "Figur".
local statue = s:create('entity', {name='SCP173', position=floor(p.start.scp173, 0.5), components={['game.SCP173']={}}})
s:create('capsule', {name='Figur', parent=statue, scale=vec3(0.4, 0.5, 0.4)})
for name, sound in pairs{Drag='StoneDrag', Door='DoorOpen173', NeckSnap1='NeckSnap1', NeckSnap2='NeckSnap2', NeckSnap3='NeckSnap3',
  Rattle1='Rattle1', Rattle2='Rattle2', Rattle3='Rattle3', Horror1='Horror1', Horror2='Horror2'} do
  s:create('sound', {name=name, parent=statue, fields={SoundId='Content/Sounds/' .. sound .. '.wav', Trigger=name, Volume=1}})
end
-- Bis der Spieler diesen Bereich verlässt, ist alles friedlich.
local function office(start, people)
  local fields = {Size=v(p.breach.size), Second=v(p.breach.second), SecondSize=v(p.breach.secondSize)}
  fields.Bridge, fields.Exit = doors.Steg.id, doors.Nord.id
  fields.Lead = figure(people[1], start, {Clip='Walk'}).id
  fields.Trail = figure(people[2], start, {Clip='Walk'}).id
  return {['game.Breach']=fields}
end
local breach = s:create('entity', {name='Breach', position=v(p.breach.pos), components=office(start, p.aftermath.office)})
s:create('sound', {name='Blackout', parent=breach, fields={SoundId='Content/Sounds/Blackout.wav', Trigger='Blackout', Volume=1}})
end

-- Was die Einleitung in der Kammer hinterlässt: Tote und die Akten, die der Spieler mitbringt.
if p.aftermath then
  for _, f in ipairs(p.aftermath.bodies) do figure(f, start, {Clip=f.clip, Hold=true}) end
  for n, i in ipairs(p.aftermath.papers) do item('Mitgebracht_' .. n, start, i, true) end
end

-- Die Einleitung: Figuren, Weg der Wachen, Orte und Stimmen. Den Ablauf steuert game.Intro.
if p.intro then
  local people, m = {}, p.intro
  for _, f in ipairs(m.figures) do people[f.name] = figure(f, start, {Clip='Idle'}).id end
  local music = m.figures[4].pos
  s:create('entity', {name='Wachenmusik', position=at(start.pos, start.yaw, {music[1], 0.9, music[3]}),
    components={['game.Voice']={Clip='Content/Voices/GuardMusic.ogg', Loop=true, Volume=0.7, Radius=4}}})
  local statue = s:create('entity', {name='SCP173', position=at(start.pos, start.yaw, m.marks.SCP173_Ort)})
  s:create('capsule', {name='Figur', parent=statue, scale=vec3(0.4, 0.5, 0.4)})
  item('Akte_SCP173', start, m.paper, true)
  local intro = s:create('entity', {name='Einleitung_Ablauf', components={['game.Intro']={Games='Content/Main.stage',
    Escort=people.Eskorte, Rear=people.Nachhut, Balcony=people.Balkonwache, Scientist=people.Franklin, First=people.Erster, Second=people.Zweiter,
    Statue=statue.id, Paper=s:find('Akte_SCP173')[1].id,
    CellDoor=doors.Zelle.id, LobbyDoor=doors.Vorraum.id, ChamberDoor=doors.Kammer.id}}})
  for n, pos in ipairs(m.route) do s:create('entity', {name=string.format('Weg_%02d', n), parent=intro, worldPosition=at(start.pos, start.yaw, pos)}) end
  for name, pos in pairs(m.marks) do s:create('entity', {name=name, parent=intro, worldPosition=at(start.pos, start.yaw, pos)}) end
  for _, a in ipairs(kaiju.assets.list('*')) do
    local name = a.path:match('^Content/Voices/(%w+)%.ogg$')
    if name and name ~= 'GuardMusic' then
      s:create('entity', {name=name, parent=intro, components={['game.Voice']={Clip=a.path}}})
    end
  end
  for n = 1, 3 do
    s:create('sound', {name='NeckSnap' .. n, parent=intro, fields={SoundId='Content/Sounds/NeckSnap' .. n .. '.wav', Trigger='NeckSnap' .. n, Volume=1}})
  end
end

s:create('entity', {name='Player', position=at(start.pos, start.yaw, p.start.player), rotation=vec3(0, p.start.yaw, 0), components={['game.Player']={}}})

s:create('entity', {name='FPSCounter', components={['game.FPSCounter']={}}})

local steps = s:create('entity', {name='Footsteps', components={['game.Footsteps']={}}})
for _, kind in ipairs{'Step', 'Run', 'StepMetal', 'RunMetal'} do
  for n = 1, 8 do
    local name = kind .. n
    s:create('sound', {name=name, parent=steps, fields={
      SoundId='Content/Sounds/' .. name .. '.wav', Trigger=name, Volume=1}})
  end
end

local hand
for _, a in ipairs(kaiju.assets.list('*')) do
  if a.path == 'Content/Textures/handsymbol.png' then hand = a.id end
end
local use = s:create('entity', {name='Interaction', components={['game.Interaction']={HandIcon=assert(hand, 'Handsymbol fehlt')}}})
local doorSounds = {{'Button', 'Button'}, {'Locked', 'ButtonLocked'}, {'Siren', 'Siren'}, {'Lever', 'Lever'},
  {'CardYes', 'CardYes'}, {'CardNo', 'CardNo'}, {'PickSmall', 'PickItem1'}, {'PickPaper', 'PickItem0'}}
for _, set in ipairs{{'', 3}, {'Big', 2}, {'Elevator', 3}} do
  for _, kind in ipairs{'Open', 'Close'} do
    for n = 1, set[2] do doorSounds[#doorSounds + 1] = {set[1] .. kind .. n, set[1] .. 'Door' .. kind .. n} end
  end
end
for _, d in ipairs(doorSounds) do
  s:create('sound', {name=d[1], parent=use, fields={SoundId='Content/Sounds/' .. d[2] .. '.wav', Trigger=d[1], Volume=1}})
end

if p.save then s:save() end
return s:summary()
