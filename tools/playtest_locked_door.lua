-- Prüft eine verschlossene Tür und ihre Meldung.
-- Aufruf: tools/playtest.sh tools/playtest_locked_door.lua
local g = kaiju.game
local function st() return g.state().gameplay end
local function door(name) return st().doors['Door_' .. name] end
local log = {}
local function check(name, ok, detail)
  local s = st()
  assert(ok, string.format('%s: %s (x %.2f, y %.2f, z %.2f, Ziel "%s")', name, tostring(detail), s.x, s.y, s.z, s.target))
  log[#log + 1] = name
end
local function go(what, key, done, limit)
  g.input({actions={{type='key_down', key=key}}})
  for _ = 1, limit or 60 do
    if done(st()) then break end
    g.step(5)
  end
  g.input({actions={{type='key_up', key=key}}})
  g.step(20)
  check(what, done(st()), 'nicht angekommen')
end

g.step(30)
go('vor der Nordtür', 'W', function(s) return s.z < -4.05 end)
go('am Knopf der Nordtür', 'D', function(s) return s.target == 'Door_Nord' end)
g.press('E')
g.step(5)
check('Nordtür ist abgeschlossen', st().message ~= '' and not door('Nord').open, st().message)
local text = {de='Die Tür scheint abgeschlossen zu sein.', en='The door appears to be locked.'}
check('Meldung in der eigenen Sprache', st().message == text[st().language], st().message)
g.step(320)
check('Meldung verschwindet', st().message == '', st().message)

return {ok=log, player=st()}
