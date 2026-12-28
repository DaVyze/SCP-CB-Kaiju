-- PLAYTEST_BREACH=1 PLAYTEST_INTRO=office PLAYTEST_START='5.87 1.8 -0.37 45' PLAYTEST_PITCH=-14 tools/playtest.sh tools/playtest_office.lua
-- Mit --params '{"photo":true}' endet der Test während der Verfolgung.
local g = kaiju.game
local function st() return g.state().gameplay end
local function alone()
  local s = st()
  assert(s.opened and not s.dead and s.power == 1 and not s.scp173.loose and s.scp173.y < -20, 'SCP-173 ist noch hier')
end
local function diagonal(key, ticks)
  g.input({actions={{type='key_down', key=key}}})
  g.hold('W', ticks)
  g.input({actions={{type='key_up', key=key}}})
end
g.step(3)
g.step(182)
alone()
assert(st().target == 'Door_Steg')
g.press('E')
g.step(90)
alone()
assert(st().doors.Door_Steg.open and not st().doors.Door_Nord.open)
diagonal('A', 57)
diagonal('D', 93)
assert(st().doors.Door_Nord.open, 'Die Angestellten fliehen nicht')
g.step(107)
local s = st()
assert(not s.scp173.loose and s.scp173.y > 0 and s.scp173.y < 1 and s.scp173.z < -1, 'SCP-173 folgt ihnen nicht')
if (kaiju.params() or {}).photo then return s.scp173 end
g.step(164)
alone()
assert(st().doors.Door_Nord.fraction == 0, 'Der Ausgang steht noch offen')
g.step(130)
alone()
assert(not st().doors.Door_Nord.open, 'Die Szene hat sich wiederholt')
return 'Steg, Verfolgung im Büro, danach allein'
