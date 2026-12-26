-- Prüft Speichern und Laden, aus der Pause und vom Startmenü. Aufruf:
-- STAGE=Start PLAYTEST_START= PLAYTEST_BAG="Card1 Paper" tools/playtest.sh tools/playtest_save.lua
local g = kaiju.game
local log = {}
local function check(name, ok, detail) assert(ok, name .. ': ' .. tostring(detail)) log[#log + 1] = name end
local function control(path)
  for _, c in ipairs(g.ui{limit=200}.controls or {}) do
    if c.path == 'root/panel/' .. path and c.active then return c end
  end
end
local function wait(name, test)
  for _ = 1, 3000 do
    local r = test()
    if r then log[#log + 1] = name return r end
  end
  error(name .. ': nicht eingetreten')
end
local function click(path)
  local c = wait(path .. ' da', function() return control(path) end)
  for _ = 1, 20 do g.state() end
  g.input({actions={{type='mouse_move', x=c.x, y=c.y}}})
  g.input({actions={{type='mouse_click', x=c.x, y=c.y, button='left'}}})
end
local function key(k) g.input({actions={{type='key_press', key=k}}}) end
local function playing() local s = g.state().gameplay return s.x and not control('resume') and not control('new') and s end
local function near(a, b) return math.abs(a.x - b.x) < 0.02 and math.abs(a.z - b.z) < 0.02 and math.abs(a.y - b.y) < 0.02 end

g.resume()
wait('Startmenü', function() return control('new') end)
for _ = 1, 60 do g.state() end
click('new')
click('start')
wait('Spiel läuft', playing)
for _ = 1, 30 do g.state() end
g.pause()
g.hold('W', 60)
g.press('C')
g.step(60)
g.resume()
key('Escape')
click('save')
wait('Gespeichert', function() local c = control('save') return c and c.disabled and not control('load').disabled end)
local a = g.state().gameplay
check('Karte und Akte dabei', a.bag == 'Card1 Paper ', a.bag)
key('Escape')
wait('weiter', playing)
g.pause()
g.press('C')
g.hold('S', 60)
check('Spieler ist woanders', not near(g.state().gameplay, a))
g.resume()
key('Escape')
click('load')
local function back(name)
  wait(name, function() local s = playing() return s and s.seed == a.seed and near(s, a) end)
  local s = g.state().gameplay
  check(name .. ' mit allem', s.bag == a.bag and s.crouch > 0.5 and math.abs(s.yaw - a.yaw) < 0.01 and s.played >= a.played and s.played < a.played + 5, s.bag .. s.crouch .. ' ' .. s.played)
end
back('aus der Pause geladen')
key('Escape')
click('start')
wait('wieder Startmenü', function() return control('new') end)
for _ = 1, 60 do g.state() end
click('load')
back('vom Startmenü geladen')
return log
