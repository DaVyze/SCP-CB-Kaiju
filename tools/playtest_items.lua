-- Prüft Gegenstände: aufnehmen, Taschen, lesen, ablegen. Aufruf:
-- PLAYTEST_PITCH=-30 PLAYTEST_START="10.4 0.3 21.6 -45" tools/playtest.sh tools/playtest_items.lua
-- Mit --params '{"photo":"bag"}' oder '{"photo":"paper"}' endet der Test für ein Bild auf dieser Seite.
local g = kaiju.game
local p = kaiju.params() or {}
local log = {}
local function st() return g.state().gameplay end
local function check(name, ok, detail) assert(ok, name .. ': ' .. tostring(detail)) log[#log + 1] = name end
local function control(path)
  for _, c in ipairs(g.ui{limit=200}.controls or {}) do
    if c.path == 'root/' .. path and c.active then return c end
  end
end
local function wait(name, test)
  for _ = 1, 400 do
    local r = test()
    if r then log[#log + 1] = name return r end
  end
  local seen = {}
  for _, c in ipairs(g.ui{limit=200}.controls or {}) do seen[#seen + 1] = c.path end
  error(name .. ': nicht eingetreten, da sind ' .. table.concat(seen, ' '))
end
local function click(path)
  local c = wait(path .. ' da', function() return control(path) end)
  for _ = 1, 20 do g.state() end
  g.input({actions={{type='mouse_move', x=c.x, y=c.y}}})
  g.input({actions={{type='mouse_click', x=c.x, y=c.y, button='left'}}})
end
local function closed() return not control('panel/resume') and not control('back') end
g.step(20)
g.press('E') g.step(5)
check('Akte aufgenommen', st().bag == 'Paper ', st().bag)
g.press('E') g.step(5)
check('Karte aufgenommen', st().bag == 'Paper Card1 ' and st().card == 1, st().bag)
g.resume()
g.input({actions={{type='key_press', key='Tab'}}})
wait('Taschen offen', function() return control('panel/item[1]/drop') end)
check('Karte ist nichts zum Lesen', not control('panel/item[1]/read'))
if p.photo == 'bag' then for _ = 1, 60 do g.state() end return log end
click('panel/item[0]/read')
wait('Akte offen', function() return control('back') and not control('panel/resume') end)
if p.photo == 'paper' then for _ = 1, 60 do g.state() end return log end
click('back')
click('panel/item[1]/drop')
wait('Taschen zu', closed)
wait('Karte abgelegt', function() return st().bag == 'Paper ' and st().card == 0 end)
for _ = 1, 20 do g.state() end
g.input({actions={{type='key_press', key='Tab'}}})
wait('Taschen wieder offen', function() return control('panel/item[0]/drop') end)
for _ = 1, 20 do g.state() end
g.input({actions={{type='key_press', key='Tab'}}})
wait('Tab schließt', closed)
return log
