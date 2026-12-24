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

-- Platzhalter für Türen an den offenen Durchgängen.
local h = p.doors.halfExtents
for _, d in ipairs(p.doors.doors) do
  s:create('cube', {name='Door_' .. d.name .. '_Placeholder',
    position=vec3(d.pos[1], d.pos[2] + h[2], d.pos[3]), rotation=vec3(0, d.yaw, 0),
    scale=vec3(h[1] * 2, h[2] * 2, h[3] * 2),
    components={rigidbody={Shape=0, BodyType=0, Extent={0.5, 0.5, 0.5}}}})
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

-- Umgebungston: Nummer 4 ist im Original "ventilation" (Data/rooms.ini).
for i, a in ipairs(p.data.sounds) do
  assert(a.id == 4, 'Umgebungston ' .. a.id .. ' ist noch nicht importiert')
  s:create('sound', {name=string.format('Ambience_%02d', i - 1), position=v(a.pos), fields={
    SoundId='Content/Sounds/ventilation.wav', Loop=true, Volume=0.8, Radius=a.range}})
end

if p.save then s:save('Main') end
return s:summary()
