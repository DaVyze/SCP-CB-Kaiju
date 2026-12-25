-- Läuft durch alle Räume hinter der Südtür und prüft Türen und Schleuse.
-- Aufruf: tools/playtest.sh tools/playtest_rooms.lua (nach Osten)
-- oder mit --params '{"route":"west"}' (Schleuse und Sackgasse)
-- oder mit --params '{"route":"keller"}' (Treppe im Lager)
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

g.step(30)
if (kaiju.params() or {}).route == 'west' then
  through('Sued', 'z', 3.5, 0, -0.5, 5)
  through('Kreuzung', 'z', 11.5, 0, -0.5, 16)
  through('Schleuse', 'x', -3.5, 16, -0.5, -4.8)
  local z = st().zones
  check('Licht scheint nicht durch die Schleusentür', z.Schleuse == 0 and z.Schleuse_Ostgang == 1 and z.Kreuzung == 1, z.Schleuse)
  check('Schleuse ist zu', not door('Schleuse_Ost').open and not door('Schleuse_Sued').open)
  go('zum Schleusenknopf', 'z', 15, function() return st().target == 'Door_Schleuse_Ost' end)
  press('Schleuse_Ost')
  g.step(95)
  z = st().zones
  check('Licht hinter den offenen Türen', z.Schleuse == 1 and z.Schleuse_Suedgang == 1 and z.Sackgasse == 0, z.Schleuse)
  check('beide Schleusentüren sind offen', door('Schleuse_Ost').open and door('Schleuse_Sued').open)
  g.input({actions={{type='key_down', key='LeftShift'}}}) -- fünf Sekunden reichen nur im Laufschritt
  go('Gang nach Norden', 'z', 13.1)
  go('in die Schleuse', 'x', -10.9)
  go('durch die Schleuse', 'z', 17.2)
  g.input({actions={{type='key_up', key='LeftShift'}}})
  g.step(360)
  check('Schleuse ist wieder zu', not door('Schleuse_Ost').open and not door('Schleuse_Sued').open
    and door('Schleuse_Ost').fraction == 0 and door('Schleuse_Sued').fraction == 0, door('Schleuse_Sued').fraction)
  go('am Knopf davor', 'z', 18.5)
  go('Knopf davor', 'x', -9.2, function() return st().target == 'Door_Schleuse_Sued' end)
  press('Schleuse_Sued')
  g.step(95)
  g.input({actions={{type='key_down', key='LeftShift'}}})
  go('vor die Öffnung', 'x', -10.85)
  go('zurück in die Schleuse', 'z', 15.4)
  g.input({actions={{type='key_up', key='LeftShift'}}})
  g.step(380)
  check('eingesperrt', door('Schleuse_Sued').fraction == 0, door('Schleuse_Sued').fraction)
  go('zum Knopf in der Schleuse', 'x', -11, function() return st().target == 'Door_Schleuse_Sued' end)
  press('Schleuse_Sued')
  g.step(95)
  go('wieder hinaus', 'z', 17.2)
  go('Südgang', 'z', 19.3)
  through('Sackgasse', 'z', 19.4, -8, -0.5, 24)
  go('vor dem Tor', 'z', 29, function() return st().z > 27.8 end)
  check('Tor hält', st().z < 28.4, st().z)
else
  through('Sued', 'z', 3.5, 0, -0.5, 5)
  through('Kreuzung', 'z', 11.5, 0, -0.5, 16)
  through('Ecke', 'x', 3.5, 16, -0.5, 8)
  through('Lager', 'z', 19.5, 8, -0.5, 24)
  check('Boden im Lager', math.abs(st().y - 0.295) < 0.05, st().y)
  if (kaiju.params() or {}).route == 'keller' then
    through('Lagerkeller', 'x', 7.6, 24, -0.5, 3.8)
    check('unten im Keller', st().y < -1, st().y)
    go('die Treppe wieder hinauf', 'x', 7.6)
  else
    go('vor der letzten Tür', 'z', 27.5)
    go('an der letzten Tür', 'x', 7.4, function() return st().target == 'Door_Weiter' end)
    press('Weiter')
    g.step(5)
    check('Tür ins Unbekannte ist verschlossen', not door('Weiter').open and st().message ~= '', st().message)
  end
end
check('im Haus geblieben', st().y > 0.2 and st().y < 0.5, st().y)
return {ok=log, player=st()}
