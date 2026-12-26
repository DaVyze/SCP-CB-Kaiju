-- Geht über das schräge Gitter hinter der zweiten Tür, jeder Schritt klingt nach Metall.
-- Aufruf ohne VSync, sonst reicht die Zeit nicht:
-- OPTIONS='{"vsync":false,"rayTracingLevel":0}' tools/playtest.sh tools/playtest_grate.lua
local g = kaiju.game
local function st() return g.state().gameplay end
local function go(what, key, done, steps)
  g.input({actions={{type='key_down', key='LeftShift'}, {type='key_down', key=key}}})
  for _ = 1, 70 do
    if done(st()) then break end
    g.step(steps or 5)
  end
  g.input({actions={{type='key_up', key=key}, {type='key_up', key='LeftShift'}}})
  g.step(12)
  local s = st()
  assert(done(s), string.format('%s: nicht angekommen (x %.2f, z %.2f, Ziel "%s")', what, s.x, s.z, s.target))
end
g.step(20)
go('vor SCP-173', 'W', function(s) return s.z < -3.2 end)
go('an SCP-173 vorbei', 'D', function(s) return s.x > 0.7 end)
go('neben der Treppe', 'W', function(s) return s.z < -3.75 end)
go('vor der Treppe', 'D', function(s) return s.x > 4.75 end)
go('Treppe hoch', 'S', function(s) return s.z > -0.1 end)
go('Stegtür', 'D', function(s) return s.target == 'Door_Steg' end, 1)
g.press('E') g.step(100)
go('über den Steg', 'D', function(s) return s.x > 9 end)
go('vor die zweite Tür', 'W', function(s) return s.z < -2.2 end, 2)
go('zweite Tür', 'D', function(s) return s.target == 'Door_Treppe' end, 1)
assert(not st().onMetal, 'Fliesen klingen nach Metall')
g.press('E') g.step(100)
local tried, metal, misses = 0, 0, {}
g.input({actions={{type='key_down', key='D'}}})
for _ = 1, 150 do
  local s = st()
  if s.x > 11.15 and s.x < 11.85 then
    tried = tried + 1
    if s.onMetal then metal = metal + 1 else misses[#misses + 1] = string.format('%.2f,%.2f', s.x, s.z) end
  end
  if s.x > 12.6 then break end
  g.step(1)
end
g.input({actions={{type='key_up', key='D'}}})
g.step(10)
assert(tried > 15, 'nicht über das Gitter gelaufen')
assert(metal == tried, metal .. ' von ' .. tried .. ' Stellen klingen nach Metall, nicht bei ' .. table.concat(misses, ' '))
local e = st()
assert(e.x > 12.3 and not e.onMetal, string.format('hinter dem Gitter: x %.2f, z %.2f, Metall %s', e.x, e.z, tostring(e.onMetal)))
return {stellen=tried}
