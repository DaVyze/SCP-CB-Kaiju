-- Läuft durch die Räume südlich des Lagers. Jede Strecke hat ihren Start:
-- PLAYTEST_START="8 0.3 32 0" tools/playtest.sh tools/playtest_zone1.lua --params '{"route":"ost"}'
-- PLAYTEST_START="8 0.3 34 0" ... '{"route":"mitte"}'
-- PLAYTEST_START="8 0.3 32 0" ... '{"route":"west"}'
-- PLAYTEST_START="24 0.3 46 0" ... '{"route":"gas"}'
-- Labore: labor "8 0.3 65 0", scp914 "-8 0.3 79 0", scp372 "-9 0.3 80 0", scp012 "-8 0.3 81 0",
-- zellen "7 0.3 80 0", scp970 "-7 0.3 96 0", aufzug "8 0.3 96 0", leitstand "9 0.3 80 0"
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
  lit('Infostelle')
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
elseif route == 'labor' then
  through('Tor_Sued_Nord', 'z', 67.5, 8, -0.5, 69.2)
  go('vor die offene Tür', 'x', 9.31)
  go('durch den Gasraum', 'z', 74.6)
  go('zur Mitte', 'x', 8)
  through('Tor_Sued_Sued', 'z', 75.5, 8, -0.5, 80)
  lit('Kreuzung_Labor')
  through('Beobachtung_Nord', 'z', 83.5, 8, -0.5, 85.5)
  through('Beobachtung_Labor', 'x', 7.6, 85.5, -0.5, 6)
  lit('Beobachtung_Labor')
  through('Beobachtung_Innen', 'z', 86, 6, -0.5, 87.5)
  lit('Beobachtung')
elseif route == 'zellen' then
  through('Zellen_Ost', 'x', 4.5, 80, -0.5, 0)
  lit('Zellen')
  check('Zellen sind dunkel', st().zones.Zellen_3 == 0, st().zones.Zellen_3)
  through('Zellen_Vorraum_Ost', 'z', 79.4, 0, -0.6, 77.9)
  through('Zellen_3', 'x', -0.5, 77.81, -0.5, -2)
  lit('Zellen_3')
elseif route == 'scp914' then
  through('SCP914', 'z', 76.5, -8, 0.5, 74.6)
  go('zum Torknopf', 'x', -6.7)
  go('an den Torknopf', 'z', 74.1, function() return st().target == 'Door_SCP914_Tor' end)
  press('SCP914_Tor')
  g.step(240)
  check('Tor ist offen', door('SCP914_Tor').fraction == 1, door('SCP914_Tor').fraction)
  go('vor die Öffnung', 'x', -8)
  go('durch das Tor', 'z', 72.3)
  lit('SCP914')
elseif route == 'scp372' then
  through('SCP372', 'x', -11.5, 80, -0.5, -14)
  go('durch das offene Tor', 'x', -15.5)
  lit('SCP372')
elseif route == 'scp012' then
  through('SCP012_Nord', 'z', 83.5, -8, -0.5, 85.375)
  go('zur Wand', 'x', -7.5)
  go('neben die Tür', 'z', 85.9, function() return st().target == 'Door_SCP012_Treppe' end)
  press('SCP012_Treppe')
  g.step(95)
  go('vor die Tür', 'z', 85.4)
  go('zur Treppe', 'x', -5.4)
  go('die Treppe hinunter', 'z', 90.8)
  check('unten', st().y < -2, st().y)
  lit('SCP012_Treppe')
  go('zum Hebel', 'x', -7.06)
  go('an den Hebel', 'z', 89.5, function() return st().target == 'Door_SCP012_Kammer' end)
  press('SCP012_Kammer')
  g.step(95)
  check('Kammer ist offen', door('SCP012_Kammer').fraction == 1)
  go('zurück vom Hebel', 'z', 90.6)
  go('vor die Kammer', 'x', -10)
  go('in die Kammer', 'z', 88)
  lit('SCP012_Kammer')
elseif route == 'scp970' then
  through('SCP970_West', 'x', -4.5, 96, 0.5, 0)
  -- Zwölf Meter geradeaus nach Norden, trotzdem bleibt man in derselben Runde.
  local walked = 0
  local function north(m)
    local last = st().z
    g.input({actions={{type='key_down', key='W'}}})
    for _ = 1, 200 do
      if m <= 0 then break end
      g.step(3)
      local d = last - st().z
      if d < -2 then d = d + 4 end -- wieder von vorn
      last, m, walked = st().z, m - d, walked + d
    end
    g.input({actions={{type='key_up', key='W'}}})
    g.step(12)
    check('weiter nach Norden', m <= 0, m)
    check('nie weiter als eine halbe Runde', math.abs(st().z - 96) <= 2.05, st().z)
  end
  local function open()
    go('neben die Tür', 'x', 0.6, function() return st().target:find('SCP970') end)
    local name = st().target
    check('Knopf', name:find('Door_SCP970_%d'), name)
    g.press('E')
    g.step(98)
    check('offen: ' .. name, st().doors[name].open and st().doors[name].fraction == 1)
    go('zurück zur Mitte', 'x', 0)
  end
  go('vor die Tür', 'z', 95.5)
  open()
  check('Kopien der Tür gehen mit', door('SCP970_0').open and door('SCP970_2').open and door('SCP970_4').open
    or door('SCP970_1').open and door('SCP970_3').open and door('SCP970_5').open)
  north(1.9)
  open()
  north(10)
  check('zwölf Meter gelaufen', walked >= 11.8, walked)
elseif route == 'aufzug' then
  -- Start vor Aufzug 1 des Lagers von SCP-939
  go('in den Aufzug', 'z', 98.8)
  go('zum Knopf', 'x', 8.6)
  go('an den Knopf', 'z', 98.1, function() return st().target == 'Door_Lager939_Aufzug_1' end)
  press('Lager939_Aufzug_1')
  g.step(700)
  check('im Keller', st().y < -21, st().y)
  check('Tür unten offen', door('Lager939_Aufzug_1_Keller').fraction == 1 and door('Lager939_Aufzug_1').fraction == 0)
  lit('Lager939_Keller_Kabine1')
  local s = st()
  go('vor die Tür', 'x', 8 - 22.8125)
  go('aus dem Aufzug', 'z', s.z - 2.2)
  lit('Lager939_Keller')
  go('zurück in den Aufzug', 'z', 100.9)
  go('zum Knopf', 'x', -14.2)
  go('an den Knopf', 'z', 100.5, function() return st().target == 'Door_Lager939_Aufzug_1_Keller' end)
  press('Lager939_Aufzug_1_Keller')
  g.step(700)
  check('wieder oben', st().y > 0 and door('Lager939_Aufzug_1').fraction == 1, st().y)
elseif route == 'leitstand' then
  through('Leitstand_West', 'x', 11.5, 80, 0.5, 13.5)
  go('zur Treppentür', 'z', 81.3)
  go('neben die Tür', 'x', 12.9, function() return st().target == 'Door_Leitstand_Treppe' end)
  press('Leitstand_Treppe')
  g.step(95)
  go('vor die Tür', 'x', 13.5)
  go('die Treppe hinauf', 'z', 86)
  check('oben', st().y > 1.5, st().y)
  lit('Leitstand')
else
  go('zur Mitte', 'z', 48)
  through('Gasschleuse_Nord', 'z', 51.5, 24, -0.5, 53.2)
  go('vor die offene Tür', 'x', 25.31)
  go('durch den Gasraum', 'z', 58.6)
  go('zur Mitte', 'x', 24)
  through('Gasschleuse_Sued', 'z', 59.5, 24, -0.5, 64)
  lit('Ecke_Suedost')
end
local standing = false
for _, floor in ipairs{0, 1.875, -3, -22} do standing = standing or st().y > floor + 0.1 and st().y < floor + 0.5 end
check('steht auf einem Boden', standing, st().y)
return {ok=log, player=st()}
