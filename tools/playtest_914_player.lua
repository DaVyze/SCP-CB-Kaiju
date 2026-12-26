-- Prüft, was SCP-914 mit einem Spieler in der Kabine macht. Aufruf:
-- PLAYTEST_914=Fine PLAYTEST_START="-10.78 0.3 69.5 180" tools/playtest.sh tools/playtest_914_player.lua --params '{"dies":false}'
-- PLAYTEST_914=Rough … --params '{"dies":true}'
local g = kaiju.game
local function st() return g.state().gameplay end
g.step(30)
assert(st().refiner.working, 'Maschine steht')
g.step(200)
assert(st().darkness == 1 or st().dead, 'Augen offen')
g.step(500)
local s = st()
assert(s.dead == kaiju.params().dies, 'tot: ' .. tostring(s.dead))
if not s.dead then assert(math.abs(s.x + 5.16) < 0.5 and s.y > 0.2, 'nicht in der Ausgabe: ' .. s.x .. ' ' .. s.y) end
return {x=s.x, y=s.y, dead=s.dead, darkness=s.darkness}
