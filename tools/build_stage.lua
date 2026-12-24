-- Baut die Stage "Main" aus den Daten des Konverters. Aufruf: tools/build_stage.sh
local p = kaiju.params()
local s = kaiju.stage.current()

for _, e in ipairs(s:find('*')) do
  if e.parent == '' then e:delete() end
end

local function v(t) return vec3(t[1], t[2], t[3]) end
local GREY = {0.5, 0.5, 0.5, 1}

kaiju.assets.place_model{id='Content/Models/' .. p.room .. '.glb', name='Room', position=vec3(0, 0, 0)}
for _, e in ipairs(s:find('surf_*')) do
  e.material = 'Content/Materials/room_' .. e.name:sub(10) .. '.material'
end

-- Der Name "...Metal" sagt der Komponente Footsteps, wie der Boden klingt.
for name, file in pairs{RoomCollision='_col.glb', RoomCollisionMetal='_col_metal.glb'} do
  s:create('entity', {name=name, components={rigidbody={
    Shape=5, BodyType=0, AssetKey='Content/Models/' .. p.room .. file}}})
end

-- Lichter: Ort und Farbe aus dem Original, Stärke und Abfall neu abgestimmt.
-- Etwas tiefer als im Original, sonst liegen sie über der Decke und beleuchten sie nicht.
for i, l in ipairs(p.data.lights) do
  s:create('light', {name=string.format('Light_%02d', i - 1), position=vec3(l.pos[1], l.pos[2] - 0.4, l.pos[3]), fields={
    Type=1, Diffuse=l.color, Specular=l.color, Ambient={l.color[1] * 0.06, l.color[2] * 0.06, l.color[3] * 0.06},
    Intensity=l.intensity * p.light, Constant=1, Linear=0.35, Quadratic=0.44, CastsShadows=true}})
end

-- Platzhalter für Einrichtungsmodelle, ohne Kollision.
for i, m in ipairs(p.data.models) do
  s:create('cube', {name=string.format('Prop_%02d_%s', i - 1, m.file:gsub('%.%w+$', '')),
    position=vec3(m.pos[1], m.pos[2] + 0.15, m.pos[3]), rotation=vec3(0, m.yaw, 0), scale=vec3(0.3, 0.3, 0.3)})
end

-- Türen: ein Rahmen, zwei Flügel Rücken an Rücken und ein Knopf auf jeder Seite,
-- Maße aus CreateDoor. Die Flügel stehen hier geschlossen, game.Door bewegt sie.
local function part(name, model, parent)
  return kaiju.assets.place_model{id='Content/Models/' .. model .. '.glb', name=name, parent=parent.id}
end
for _, d in ipairs(p.doors.doors) do
  local door = s:create('entity', {name='Door_' .. d.name, position=v(d.pos), rotation=vec3(0, d.yaw, 0),
    components={['game.Door']={Open=d.open or false, Locked=d.locked or false}}})
  part('Frame', 'door_frame', door)
  -- Kaiju dreht die Position von Kindern nicht mit, daher Weltkoordinaten.
  local sin, cos = math.sin(math.rad(d.yaw)), math.cos(math.rad(d.yaw))
  local function at(x, y, z)
    return vec3(d.pos[1] + x * cos + z * sin, d.pos[2] + y, d.pos[3] - x * sin + z * cos)
  end
  for n = 1, 2 do
    local side = n == 1 and 1 or -1
    local turn = vec3(0, n == 1 and 0 or 180, 0)
    if n <= (d.leaves or 2) then
      local leaf = s:create('entity', {name='Leaf' .. n, parent=door, worldPosition=at(0, 0, -side / 32), rotation=turn,
        components={rigidbody={Shape=0, BodyType=1, Extent={102 / 256, 156 / 256, 8 / 256}, BoxOffset={0, 156 / 256, 0}}}})
      part('Mesh', 'door_leaf', leaf)
    end
    local b = s:create('entity', {name='Button' .. n, parent=door, rotation=turn,
      worldPosition=d.buttons and v(d.buttons[n]) or at(side * 0.6, 0.7, side * 0.1)})
    part('Mesh', 'door_button', b)
  end
end

local w = p.data.waypoints
-- SCP-173: schlichte Kapsel, bewusst ohne Ähnlichkeit zum Original.
s:create('capsule', {name='SCP173_Placeholder', position=vec3(w[7][1], 0.5, w[7][3]), scale=vec3(0.4, 0.5, 0.4)})

s:create('entity', {name='Player', position=vec3(w[8][1], 0.3, w[8][3]), components={['game.Player']={}}})

s:create('entity', {name='BlinkHUD', components={['game.BlinkHUD']={}}})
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
local doorSounds = {{'Button', 'Button'}, {'Locked', 'ButtonLocked'}}
for _, kind in ipairs{'Open', 'Close'} do
  for n = 1, 3 do doorSounds[#doorSounds + 1] = {kind .. n, 'Door' .. kind .. n} end
end
for _, d in ipairs(doorSounds) do
  s:create('sound', {name=d[1], parent=use, fields={SoundId='Content/Sounds/' .. d[2] .. '.wav', Trigger=d[1], Volume=1}})
end

-- Umgebungston: Nummer 4 ist im Original "ventilation" (Data/rooms.ini).
for i, a in ipairs(p.data.sounds) do
  assert(a.id == 4, 'Umgebungston ' .. a.id .. ' ist noch nicht importiert')
  s:create('sound', {name=string.format('Ambience_%02d', i - 1), position=v(a.pos), fields={
    SoundId='Content/Sounds/ventilation.wav', Loop=true, Volume=0.8, Radius=a.range}})
end

if p.save then s:save() end
return s:summary()
