-- Baut die Stage "Main" aus dem Bauplan tools/rooms.json und den Daten des Konverters. Aufruf: tools/build_stage.sh
local p = kaiju.params()
local s = kaiju.stage.current()

for _, e in ipairs(s:find('*')) do
  if e.parent == '' then e:delete() end
end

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

local rooms = {}
for _, r in ipairs(p.rooms) do
  rooms[r.name] = r
  local root = s:create('entity', {name=r.name, position=v(r.pos), rotation=vec3(0, r.yaw, 0)})
  model(r.model, r.name .. '_Raum', root)
  -- Der Name "...Metal" sagt der Komponente Footsteps, wie der Boden klingt.
  for name, file in pairs{Collision='_col', CollisionMetal=r.metal and '_col_metal' or nil} do
    s:create('entity', {name=r.name .. '_' .. name, parent=root, components={rigidbody={
      Shape=5, BodyType=0, AssetKey='Content/Models/' .. r.model .. file .. '.glb'}}})
  end

  -- Lichter: Ort und Farbe aus dem Original, Stärke und Abfall neu abgestimmt.
  -- "keep" nennt die Lichter ohne Hängelampe, alle anderen ersetzen die Lampen.
  -- Manche liegen im Original über der Decke, "drop" holt sie in den Raum.
  for _, i in ipairs(r.keep or {}) do
    local l = r.data.lights[i + 1]
    s:create('light', {name=string.format('%s_Light_%02d', r.name, i), parent=root,
      worldPosition=at(r.pos, r.yaw, {l.pos[1], l.pos[2] - (r.drop or 0), l.pos[3]}),
      fields=light(l.color, l.intensity * r.light, 1)})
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
      rotation=vec3(0, x.yaw or 0, 0), scale=vec3(x.scale or 1, x.scale or 1, x.scale or 1),
      components=x.fan and {['game.Fan']={}} or nil})
    model(x.model, x.fan and 'Rotor' or 'Mesh', e)
    for _, name in ipairs(x.fan and {'On', 'Off', 'Loop'} or {}) do
      s:create('sound', {name=name, parent=e, worldPosition=at(r.pos, r.yaw, x.pos), fields={
        SoundId='Content/Sounds/Fan' .. name .. '.wav', Trigger=name, Volume=1}})
    end
  end

  local sounds = {[2]='lowdrone', [4]='ventilation', [5]='drip', [6]='Alarm'} -- Nummern aus Data/rooms.ini
  for i, a in ipairs(r.data.sounds or {}) do
    s:create('sound', {name=string.format('%s_Ambience_%02d', r.name, i - 1), parent=root,
      worldPosition=at(r.pos, r.yaw, a.pos), fields={
      SoundId='Content/Sounds/' .. assert(sounds[a.id], 'Umgebungston ' .. a.id .. ' fehlt') .. '.wav',
      Loop=true, Volume=0.8, Radius=a.range}})
  end
end

-- Türen: ein Rahmen, zwei Flügel Rücken an Rücken und ein Knopf auf jeder Seite,
-- Maße aus CreateDoor. Die Flügel stehen hier geschlossen, game.Door bewegt sie.
local doors = {}
for _, d in ipairs(p.doors) do
  local r = rooms[d.room]
  local pos, yaw = at(r.pos, r.yaw, d.pos), r.yaw + d.yaw
  local here = {pos.x, pos.y, pos.z}
  local door = s:create('entity', {name='Door_' .. d.name, position=pos, rotation=vec3(0, yaw, 0)})
  doors[d.name] = door
  model('door_frame', 'Frame', door)
  for n = 1, d.leaves or 2 do
    local side = n == 1 and 1 or -1
    local leaf = s:create('entity', {name='Leaf' .. n, parent=door, worldPosition=at(here, yaw, {0, 0, -side / 32}),
      rotation=vec3(0, n == 1 and 0 or 180, 0),
      components={rigidbody={Shape=0, BodyType=1, Extent={102 / 256, 156 / 256, 8 / 256}, BoxOffset={0, 156 / 256, 0}}}})
    model('door_' .. (d.leaf or 'leaf'), 'Mesh', leaf)
  end
  local depth = d.buttonDepth or 0.1
  for n, b in ipairs(d.buttons or {{}, {}}) do
    local side = n == 1 and 1 or -1
    local button = s:create('entity', {name='Button' .. n, parent=door,
      worldPosition=b.pos and at(r.pos, r.yaw, b.pos) or at(here, yaw, {side * 0.6, 0.7, side * depth}),
      rotation=vec3(0, b.yaw and b.yaw - d.yaw or (n == 1 and 0 or 180), 0)})
    model('door_button', 'Mesh', button)
  end
end
for _, d in ipairs(p.doors) do
  doors[d.name].components = {['game.Door']={Open=d.open or false, Locked=d.locked or false,
    StaysOpen=d.staysOpen or 0, Linked=d.linked and doors[d.linked].id or nil}}
end

-- Große Tore, die im Original nur mit Zugangskarte aufgehen. Hier stehen sie fest.
for _, g in ipairs(p.gates) do
  local r = rooms[g.room]
  local gate = s:create('entity', {name='Gate_' .. g.name, position=at(r.pos, r.yaw, g.pos), rotation=vec3(0, r.yaw + g.yaw, 0),
    components={rigidbody={Shape=0, BodyType=0, Extent={2, 1.5, 0.15}, BoxOffset={0, 1.5, 0}}}})
  model('door_gate_left', 'Left', gate)
  model('door_gate_right', 'Right', gate)
end

-- Lichtbereiche: Türen trennen sie, hinter geschlossenen Türen gehen die Lampen aus.
-- Ohne Angabe ist der ganze Raum ein Bereich.
local zones = s:create('entity', {name='ZoneLights', components={['game.ZoneLights']={}}})
for _, r in ipairs(p.rooms) do
  for _, z in ipairs(r.zones or {{name=r.name, min={-4, -0.2, -4}, max={4, 4, 4}}}) do
    local a, b = at(r.pos, r.yaw, z.min), at(r.pos, r.yaw, z.max)
    s:create('entity', {name='Zone_' .. z.name, parent=zones, position=vec3((a.x + b.x) / 2, (a.y + b.y) / 2, (a.z + b.z) / 2),
      components={['game.LightZone']={Zone=z.name, Size=vec3(math.abs(a.x - b.x), math.abs(a.y - b.y), math.abs(a.z - b.z))}}})
  end
end

local start = rooms[p.start.room]
local w = start.data.waypoints
local function floor(n, y) return at(start.pos, start.yaw, {w[n][1], y, w[n][3]}) end
-- SCP-173: schlichte Kapsel, bewusst ohne Ähnlichkeit zum Original.
s:create('capsule', {name='SCP173_Placeholder', position=floor(p.start.scp173, 0.5), scale=vec3(0.4, 0.5, 0.4)})

s:create('entity', {name='Player', position=floor(p.start.player, 0.3), components={['game.Player']={}}})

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
local doorSounds = {{'Button', 'Button'}, {'Locked', 'ButtonLocked'}, {'Siren', 'Siren'}}
for _, kind in ipairs{'Open', 'Close'} do
  for n = 1, 3 do doorSounds[#doorSounds + 1] = {kind .. n, 'Door' .. kind .. n} end
end
for _, d in ipairs(doorSounds) do
  s:create('sound', {name=d[1], parent=use, fields={SoundId='Content/Sounds/' .. d[2] .. '.wav', Trigger=d[1], Volume=1}})
end

if p.save then s:save() end
return s:summary()
