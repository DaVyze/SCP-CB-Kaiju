-- Prüft die Einleitung in Teilen, weil Kaiju nach 30 s abbricht. Aufruf:
-- STAGE=Intro PLAYTEST_START= PLAYTEST_INTRO=leave tools/playtest.sh tools/playtest_intro.lua --params '{"part":"way"}'
-- Weitere Teile (PLAYTEST_INTRO → part): door → door, lobby → lobby, chamber → chamber, loose → escape,
-- way → flee (rennt zurück; back=true: kommt nach der Warnung wieder mit), door → bolt (rennt von der Tür weg),
-- leave → stay (bleibt in der Zelle), way → lag (läuft nicht mit), lobby → refuse (geht nicht hinein), loose → linger (bleibt in der Kammer)
-- STAGE=Start OPTIONS='{"intro":true,"danger":2}' ... '{"part":"menu","danger":2}' beginnt im Startmenü
local g = kaiju.game
local p = kaiju.params() or {}
local log = {}
local heard = {}
local function st() -- achtet nebenbei darauf, dass nie zwei durcheinanderreden
  local s = g.state().gameplay
  local talk = s.talk or {}
  local dialogue = #talk == 2 and talk[1]:match('^Conversation%d') and talk[1]:sub(1, -2) == talk[2]:sub(1, -2)
  assert(#talk < 2 or dialogue, 'durcheinander: ' .. table.concat(talk, ', '))
  for _, name in ipairs(talk) do
    if not heard[name] then heard[name] = true log[#log + 1] = '„' .. name .. '“' end
  end
  return s
end
local function check(name, ok, detail)
  local s = st()
  assert(ok, string.format('%s: %s (%s, x %.2f, z %.2f, "%s")', name, tostring(detail), tostring(s.intro), s.x, s.z, s.message or ''))
  log[#log + 1] = name
end
-- Geht mit den Tasten, die der Richtung am nächsten kommen, bis stop() oder das Ziel erreicht ist.
local held = {}
local function keys(want)
  local acts = {}
  for _, k in ipairs{'W', 'A', 'S', 'D'} do
    if (want[k] or false) ~= (held[k] or false) then acts[#acts + 1] = {type=want[k] and 'key_down' or 'key_up', key=k} end
  end
  if #acts > 0 then g.input({actions=acts}) end
  held = want
end
local function go(x, z, stop)
  for n = 1, p.tries or 140 do
    local s = st()
    local dx, dz = x - s.x, z - s.z
    if stop and stop(s) or math.sqrt(dx * dx + dz * dz) < 0.25 then keys{} return true end
    local a = math.rad(s.yaw)
    local ahead, right = -dx * math.sin(a) - dz * math.cos(a), dx * math.cos(a) - dz * math.sin(a)
    local far = math.max(math.abs(ahead), math.abs(right))
    keys{W=ahead > far * 0.4, S=ahead < -far * 0.4, D=right > far * 0.4, A=right < -far * 0.4}
    g.step(6)
  end
  keys{}
  return false
end
local function until_(name, seconds, test)
  for _ = 1, seconds * 6 do
    if test(st()) then log[#log + 1] = name return end
    g.step(10)
  end
  check(name, false, 'nicht eingetreten')
end
local function phase(want) return function(s) return s.intro == want end end
local function control(path)
  for _, c in ipairs(g.ui{limit=200}.controls or {}) do
    if c.path == 'root/panel/' .. path and c.active then return c end
  end
end
local function wait(name, test)
  for _ = 1, 3000 do local r = test() if r then log[#log + 1] = name return r end end
  error(name .. ': nicht eingetreten')
end
local function click(path)
  local c = wait(path .. ' sichtbar', function() return control(path) end)
  for _ = 1, 60 do g.state() end
  g.input({actions={{type='mouse_move', x=c.x, y=c.y}}})
  g.input({actions={{type='mouse_click', x=c.x, y=c.y, button='left'}}})
end
if p.part == 'menu' then
  g.resume()
  for _ = 1, 20 do -- Klicks zählen erst, wenn die Seite eine Weile steht
    if control('introRow/intro') then break end
    if control('new') then click('new') end
  end
  wait('Schalter für die Einleitung', function() return control('introRow/intro') end)
  if p.toggle then click('introRow/intro') end
  if p.photo then for _ = 1, 60 do g.state() end return log end
  click('start')
  local s = wait('Spiel läuft', function() local s = st() return s.x and s end)
  local want = p.danger > 0 and not p.toggle
  check('Einleitung', (s.intro == 'cell') == want and s.opened == want, s.intro)
  g.input({actions={{type='key_press', key='Escape'}}})
  local save = wait('Pause', function() return control('save') end)
  check('Speichern', (save.disabled or false) == want, save.disabled)
  return log
end
g.step(20)
if p.part == 'way' then
  until_('Tür der Zelle ist offen', 4, function(s) return s.doors.Door_Zelle.fraction == 1 end)
  check('verlässt die Zelle', go(-16, -2.8, phase('way')), 'nicht angekommen')
  for i, w in ipairs{{-20, -3}, {-26, -3}, {-31.4, -3}, {-32.4, -1.8}, {-32.4, 1}, {-32.2, 4}, {-31, 4.85}, {-26, 4.85}, {-20, 4.85}, {-13, 4.87}, {-8.2, 4.7}} do
    check('Wegpunkt ' .. i, go(w[1], w[2], phase('door')), 'nicht angekommen')
    if i == p.stop then return log end
  end
  until_('Wache ist am Ziel', 12, phase('door'))
elseif p.part == 'door' then
  until_('Dokument wird gereicht', 14, function(s) return s.target == 'Dokument' end)
  if p.photo then return log end
  g.press('E') g.step(5)
  check('Dokument genommen', st().bag == 'Paper ', st().bag)
  until_('Tür geht auf', 5, function(s) return s.doors.Door_Vorraum.fraction == 1 end)
  go(-5, 2.3) check('geht hindurch', go(-2.5, 2.6, phase('lobby')), 'nicht angekommen')
elseif p.part == 'lobby' then
  until_('Kammer geht auf', 8, function(s) return s.doors.Door_Kammer.fraction == 1 end)
  check('sieht hinein', go(-0.6, -1), 'nicht angekommen') g.step(p.wait or 120)
  if p.photo then return log end
  check('geht hinein', go(2.2, -0.9), 'nicht angekommen')
  until_('Tor schließt', 12, phase('chamber'))
elseif p.part == 'chamber' then
  until_('Tor zu', 5, function(s) return s.doors.Door_Kammer.fraction == 0 end)
  until_('Tor wieder auf', 10, function(s) return s.doors.Door_Kammer.fraction == 1 end)
  until_('Ausbruch', 20, phase('loose'))
elseif p.part == 'escape' or p.part == 'linger' then
  if p.photo then g.step(p.photo) return log end
  g.step(177)
  check('beide Morde sind vorbei', st().intro == 'loose' and st().darkness < 0.5, st().darkness)
  if p.part == 'escape' then
    check('geht zum Ausgang', go(0.6, -1.2), 'nicht angekommen')
  end
  until_('Balkonwache schießt', 3, phase('balcony'))
  local s = st()
  local x, z = s.x, s.z
  g.step(198)
  g.resume()
  for _ = 1, 3000 do s = st() if not s.intro and s.x and s.scp173 then break end end
  check('weiter im Spiel', s.opened and s.x and not s.intro, s.x)
  check('an derselben Stelle', math.abs(s.x - x - 14.5) < 0.6 and math.abs(s.z - z + 5.125) < 0.6 and s.y > 1.6, s.y)
  for _ = 1, 3000 do s = st() if s.darkness < 0.1 then break end end
  check('es wird wieder hell', s.darkness < 0.1, s.darkness)
  if p.breach then -- mit PLAYTEST_BREACH=1
    g.pause()
    g.step(240)
    s = st()
    check('nach dem Ausbruch allein', not s.dead and not s.scp173.loose and s.scp173.y < -20, s.scp173.y)
    g.resume()
  end
  if p.after then -- Bild der Kammer danach
    g.input({actions={{type='key_down', key='S'}}})
    for _ = 1, p.after do g.state() end
    g.input({actions={{type='key_up', key='S'}}})
  end
elseif p.part == 'flee' then
  local s = st()
  local guard = s.guards.escort
  go(p.x or -12, p.z or -3)
  if p.x2 then go(p.x2, p.z2) end
  if p.back then
    until_('Wachen kommen hinterher', 12, function(s) return s.guards.escort < guard - 3 or s.guards.escort < 4 end)
    check('lebt noch', not st().dead, 'erschossen')
    local at = st().guards.escort
    check('geht wieder mit', go(-26, -3), 'nicht angekommen')
    until_('Wache führt weiter', 12, function(s) return s.guards.escort > at + 5 end)
    check('lebt noch', not st().dead, 'erschossen')
    return log
  end
  until_('stirbt', 28, function(s) return s.dead end)
  s = st()
  log[#log + 1] = string.format('Wachen bei %.1f und %.1f, Spieler x %.1f z %.1f', s.guards.escort, s.guards.rear, s.x, s.z)
elseif p.part == 'bolt' then
  go(-14, 4.87) -- meist steht die zweite Wache in der Tür
  until_('stirbt', 50, function(s) return s.dead end)
elseif p.part == 'stay' or p.part == 'lag' or p.part == 'refuse' then
  until_('stirbt', 60, function(s) return s.dead end)
end
if p.again then -- nach einem Tod: "Nochmal"
  g.step(200) -- die Todesseite kommt nach 2,5 s
  g.resume()
  local s
  for _ = 1, 5 do -- Klicks zählen erst, wenn die Seite eine Weile steht
    if control('again') then click('again') end
    for _ = 1, 200 do s = st() if s.x and not s.dead then break end end
    if s.x and not s.dead then break end
  end
  check('Einleitung beginnt von vorn', s.intro and s.x and not s.dead, s.intro)
end
if p.save then -- nach der Einleitung: speichern und laden
  g.resume()
  g.input({actions={{type='key_press', key='Escape'}}})
  click('save')
  for _ = 1, 60 do g.state() end
  click('load')
  local s = wait('geladen', function() local s = st() return s.x and not control('save') and s end)
  check('Einleitung bleibt vorbei', s.opened and not s.intro, tostring(s.opened) .. tostring(s.intro))
end
return log
