-- Prüft SCP-914: Karte in die Kabine legen, Regler auf Fine, Schlüssel drehen, Ergebnis holen. Aufruf:
-- PLAYTEST_BAG="Card1" PLAYTEST_PITCH=-6 PLAYTEST_START="-10.6 0.3 70.1 0" tools/playtest.sh tools/playtest_914.lua
local g = kaiju.game
local p = kaiju.params() or {}
local log = {}
local function st() return g.state().gameplay end
local function check(name, ok, detail) assert(ok, name .. ': ' .. tostring(detail)) log[#log + 1] = name end
local function control(path)
  for _, c in ipairs(g.ui{limit=200}.controls or {}) do
    if c.path == 'root/panel/' .. path and c.active then return c end
  end
end
local function wait(name, test)
  for _ = 1, 400 do
    local r = test()
    if r then log[#log + 1] = name return r end
  end
  error(name .. ': nicht eingetreten')
end
g.step(20)
check('Karte dabei', st().card == 1, st().bag)
g.resume()
g.input({actions={{type='key_press', key='Tab'}}})
local c = wait('Taschen offen', function() return control('item[0]/drop') end)
for _ = 1, 20 do g.state() end
g.input({actions={{type='mouse_move', x=c.x, y=c.y}}})
g.input({actions={{type='mouse_click', x=c.x, y=c.y, button='left'}}})
wait('Karte liegt', function() return st().card == 0 and not control('resume') end)
g.pause()
g.step(5)
local function hold(keys) for key in keys:gmatch('.') do g.hold(key, 30) end end
local function use(name, key)
  for _ = 1, 12 do
    if st().target == name then break end
    g.hold(key, 6)
  end
  check('Griff nach ' .. name, st().target == name, st().target .. ' bei ' .. st().x .. ' ' .. st().z)
  g.press('E')
  g.step(3)
end
hold('SSSSDDDDDDD')
use('SCP914_Regler', 'W')
check('Regler auf Fine', st().refiner.setting == 'Fine', st().refiner.setting)
use('SCP914_Schluessel', 'S')
check('Maschine läuft', st().refiner.working)
g.step(200)
check('Kabinen zu', not st().doors.Door_SCP914_Eingang.open and not st().doors.Door_SCP914_Ausgang.open)
if p.photo then return log end
hold('SDDDDDDDDD')
g.step(280)
check('Maschine fertig', not st().refiner.working)
check('Kabinen offen', st().doors.Door_SCP914_Ausgang.open)
hold('WWWWWW')
check('Karte erreichbar', st().target:find('SCP914_Vorrat_Card2'), st().target .. ' bei ' .. st().x .. ' ' .. st().z)
g.press('E')
g.step(5)
check('bessere Karte', st().card == 2, st().bag)
return log
