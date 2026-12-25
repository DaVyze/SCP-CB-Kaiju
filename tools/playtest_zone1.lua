-- Läuft durch die Räume südlich des Lagers. Jede Strecke hat ihren Start:
-- PLAYTEST_START="8 0.3 32 0" tools/playtest.sh tools/playtest_zone1.lua --params '{"route":"ost"}'
-- PLAYTEST_START="8 0.3 34 0" ... '{"route":"mitte"}'
-- PLAYTEST_START="8 0.3 32 0" ... '{"route":"west"}'
-- PLAYTEST_START="24 0.3 46 0" ... '{"route":"gas"}'
local g = kaiju.game
local function st() return g.state().gameplay end
local function door(name) return st().doors['Door_' .. name] end
local log = {}
local function check(name, ok, detail)
  local s = st()
  assert(ok, string.format('%s: %s (x %.2f, y %.2f, z %.2f, Ziel "%s")', name, tostring(detail), s.x, s.y, s.z, s.target))
  log[#log + 1] = name
end
-- Rennt mit einer Taste, bis die Koordinate axis den Wert erreicht hat.
local KEYS = {['x+']='D', ['x-']='A', ['z+']='S', ['z-']='W'}
local function go(what, axis, to, stop)
  local dir = to > st()[axis] and '+' or '-'
  local key = KEYS[axis .. dir]
  local function done() local a = st()[axis] return dir == '+' and a >= to or dir == '-' and a <= to end
  g.input({actions={{type='key_down', key=key}}})
  for _ = 1, 150 do
    if done() or stop and stop() then break end
    g.step(3)
  end
  g.input({actions={{type='key_up', key=key}}})
  g.step(12)
  check(what, done() or stop and stop(), 'nicht angekommen')
end
local function press(name)
  check('Knopf ' .. name, st().target == 'Door_' .. name, st().target)
  g.press('E')
  g.step(3)
end
-- Geht vor eine Tür, öffnet sie und läuft durch. axis ist die Laufrichtung, mid
-- die Mitte der Öffnung, side die Seite des Knopfs und to das Ziel dahinter.
local function through(name, axis, front, mid, side, to)
  local other = axis == 'x' and 'z' or 'x'
  go('vor ' .. name, axis, front)
  go('neben ' .. name, other, mid + side, function() return st().target == 'Door_' .. name end)
  press(name)
  g.step(95)
  check(name .. ' ist offen', door(name).open and not door(name).moving, door(name).fraction)
  go('Mitte ' .. name, other, mid)
  go('durch ' .. name, axis, to)
end

local function lit(zone) check('Licht an in ' .. zone, st().zones[zone] == 1, st().zones[zone]) end

g.step(30)
local route = kaiju.params().route
if route == 'ost' then
  lit('Kreuzung_Nord')
  check('Licht aus hinter der Tür', st().zones.Ventilator == 0, st().zones.Ventilator)
  through('Kreuzung_Nord_Ost', 'x', 11.5, 32, 0.5, 14)
  lit('Ventilator')
  through('Ecke_Ost', 'x', 19.5, 32, 0.5, 24)
  through('Nische', 'z', 35.5, 24, -0.5, 38)
  through('Nische_Sued', 'z', 43.5, 24, -0.5, 48)
  lit('Abzweig_Ost')
  through('Tuerraum_Ost', 'x', 20.5, 48, -0.5, 19)
  go('in den Türraum', 'x', 16)
  local east, west = door('Tuerraum_Innen_Ost').open, door('Tuerraum_Innen_West').open
  check('nur eine Innentür offen', east and not west)
  go('in die Nische', 'z', 51)
  go('am Knopf in der Nische', 'x', 15.6, function() return st().target == 'Door_Tuerraum_Innen_West' end)
  press('Tuerraum_Innen_West')
  g.step(95)
  check('Innentüren haben getauscht', door('Tuerraum_Innen_West').fraction == 1 and door('Tuerraum_Innen_Ost').fraction == 0)
  go('zurück aus der Nische', 'z', 48)
  go('durch die Innentür', 'x', 13.2)
  through('Tuerraum_West', 'x', 12.5, 48, -0.5, 8)
  lit('Kreuzung_Mitte')
elseif route == 'mitte' then
  through('Kreuzung_Nord_Sued', 'z', 35.5, 8, -0.5, 40)
  lit('Tesla')
  through('Tesla_Sued', 'z', 43.5, 8, -0.5, 48)
  through('Kreuzung_Mitte_West', 'x', 4.5, 48, -0.5, 2)
  lit('Abzweig_West')
  go('zurück zur Kreuzung', 'x', 8)
  through('Kreuzung_Mitte_Sued', 'z', 51.5, 8, -0.5, 56)
  through('Gitterweg_Sued', 'z', 59.5, 8, -0.5, 64)
  lit('Abzweig_Sued')
  through('Flur_Sued_West', 'x', 11.5, 64, 0.5, 16)
  through('Flur_Sued_Ost', 'x', 19.5, 64, 0.5, 24)
  lit('Ecke_Suedost')
elseif route == 'west' then
  through('Kreuzung_Nord_West', 'x', 4.5, 32, -0.5, 3.2)
  go('am Knopf der Schleuse', 'z', 31, function() return st().target == 'Door_Schleuse_West_Ost' end)
  press('Schleuse_West_Ost')
  check('Schleuse bleibt zu', not door('Schleuse_West_Ost').open and st().message ~= '', st().message)
  go('Gang nach Süden', 'z', 35.2)
  go('Gang nach Westen', 'x', 0)
  through('Gang_West', 'z', 35.5, 0, -0.5, 40)
  through('Gang_West_Sued', 'z', 43.5, 0, -0.5, 48)
  through('Aufzug_Nord', 'z', 51.5, 0, -0.5, 56)
  lit('Aufzug')
  go('in den Aufzug', 'x', -2.9)
  check('Aufzugtür bleibt offen', door('Aufzug_Kabine').open)
  go('aus dem Aufzug', 'x', 0)
  through('Aufzug_Sued', 'z', 59.5, 0, -0.5, 64)
  through('Ecke_Suedwest', 'x', 3.5, 64, 0.5, 8)
else
  go('zur Mitte', 'z', 48)
  through('Gasschleuse_Nord', 'z', 51.5, 24, -0.5, 53.2)
  go('vor die offene Tür', 'x', 25.31)
  go('durch den Gasraum', 'z', 58.6)
  go('zur Mitte', 'x', 24)
  through('Gasschleuse_Sued', 'z', 59.5, 24, -0.5, 64)
  lit('Ecke_Suedost')
end
check('im Haus geblieben', st().y > 0.1 and st().y < 0.5, st().y)
return {ok=log, player=st()}
