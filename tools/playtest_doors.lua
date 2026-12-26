-- Läuft zu den Türen und prüft Knöpfe, Bewegung und Kollision.
-- Aufruf: tools/playtest.sh tools/playtest_doors.lua
local g = kaiju.game
local function st() return g.state().gameplay end
local function door(name) return st().doors['Door_' .. name] end
local log = {}
local function check(name, ok, detail)
  local s = st()
  assert(ok, string.format('%s: %s (x %.2f, y %.2f, z %.2f, Ziel "%s")', name, tostring(detail), s.x, s.y, s.z, s.target))
  log[#log + 1] = name
end
local function go(what, key, done, run)
  if run then g.input({actions={{type='key_down', key='LeftShift'}}}) end
  g.input({actions={{type='key_down', key=key}}})
  for _ = 1, 60 do
    if done(st()) then break end
    g.step(5)
  end
  g.input({actions={{type='key_up', key=key}, {type='key_up', key='LeftShift'}}})
  g.step(20)
  check(what, done(st()), 'nicht angekommen')
end

g.step(30)
check('Türen stehen wie im Original', not door('West').open and not door('Nord').open and not door('Sued').open
  and not door('Steg').open and not door('Treppe').open and door('Kontrollraum').open)
check('kein Knopf in Reichweite', st().target == '')

go('vor SCP-173', 'W', function(s) return s.z < -3.2 end, true)
go('an SCP-173 vorbei', 'D', function(s) return s.x > 0.7 end)
go('neben der Treppe', 'W', function(s) return s.z < -3.75 end, true)
go('vor der Treppe', 'D', function(s) return s.x > 4.75 end, true)
go('Treppe hoch durch die offene Tür', 'S', function(s) return s.z > -0.1 end, true)
check('oben', st().y > 1.75, st().y)
check('Knopf der Stegtür', st().target == 'Door_Steg', st().target)
go('geschlossene Tür hält auf', 'D', function(s) return s.x > 5.1 end)
g.hold('D', 60)
check('kein Durchkommen', st().x < 5.3, st().x)

g.press('E')
g.step(40)
check('Tür geht auf', door('Steg').moving and door('Steg').fraction > 0.2, door('Steg').fraction)
check('Knopf ruht solange', st().target == '', st().target)
g.press('E')
g.step(60)
check('Tür ist offen', door('Steg').open and not door('Steg').moving, door('Steg').fraction)
go('Mitte der Öffnung', 'W', function(s) return s.z < -0.15 end)
go('Knopf wieder erreichbar', 'D', function(s) return s.x > 5.05 end)
g.press('E')
g.hold('D', 25)
check('steht in der schließenden Tür', door('Steg').moving and math.abs(st().x - 5.4375) < 0.2, st().x)
g.step(80)
check('Tür schiebt den Spieler heraus', not door('Steg').moving and math.abs(st().x - 5.4375) > 0.2, st().x)
check('Spieler steht noch oben', st().y > 1.7 and st().y < 1.9, st().y)
if st().x > 5.4375 then
  go('Knopf auf der anderen Seite', 'W', function(s) return s.target == 'Door_Steg' end)
  g.press('E')
  g.step(100)
  go('zurück vor die Öffnung', 'S', function(s) return s.z > -0.3 end)
  go('durch die Tür zurück', 'A', function(s) return s.x < 5 end)
else
  g.press('E')
  g.step(100)
  go('durch die Tür', 'D', function(s) return s.x > 5.9 end)
end
return {ok=log, player=st()}
