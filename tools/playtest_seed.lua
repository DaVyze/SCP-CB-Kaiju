-- Startet über die Seite "Neues Spiel" eine Zufallskarte. Aufruf zum Beispiel:
-- PLAYTEST_SEED=173 PLAYTEST_START="0 0.3 0 0" STAGE=Start tools/playtest.sh tools/playtest_seed.lua --out karte.png
-- Wo welcher Raum steht, sagt MAP_SEED=173 go test ./gameplay -run TestPrintMap in src/.
local g = kaiju.game
local p = kaiju.params() or {}
local function control(path)
  for _, c in ipairs(g.ui{limit=200}.controls or {}) do
    if c.path == 'root/panel/' .. path and c.active then return c end
  end
end
local function wait(name, test)
  for _ = 1, 400 do
    local r = test()
    if r then return r end
  end
  error(name .. ': nicht eingetreten')
end
local function click(path)
  local c = wait(path .. ' sichtbar', function() return control(path) end)
  g.input({actions={{type='mouse_move', x=c.x, y=c.y}}})
  g.input({actions={{type='mouse_click', x=c.x, y=c.y, button='left'}}})
end
g.resume()
wait('Startmenü', function() return control('new') end)
for _ = 1, 40 do g.state() end -- Klicks zählen erst nach dem ersten Aufbau
click('new')
wait('Seite für ein neues Spiel', function() return control('start') end)
for _ = 1, 20 do g.state() end
if p.page then return g.ui{limit=200}.controls end
click('start')
local s = wait('Spiel läuft', function() local s = g.state().gameplay return s.x and s end)
assert(s.seed, 'kein Seed')
g.pause()
g.step(60)
local function st() return g.state().gameplay end
if p.lift then -- sucht in der Kabine den Knopf und fährt mit
  local from = st()
  for _, key in ipairs{'W', 'D', 'S', 'S', 'A', 'A', 'W', 'W', 'D'} do
    if st().target:find('Aufzug') then break end
    g.input({actions={{type='key_down', key=key}}})
    for _ = 1, 8 do
      g.step(4)
      if st().target:find('Aufzug') then break end
    end
    g.input({actions={{type='key_up', key=key}}})
  end
  local button = st().target
  assert(button:find('Aufzug'), 'kein Knopf zu sehen')
  g.press('E')
  g.step(660)
  local to, open = st(), nil
  for name, d in pairs(to.doors) do
    if math.abs(to.y - from.y) > 2 and name:find('Aufzug') and d.fraction > 0.9 then open = name end
  end
  assert(math.abs(to.y - from.y) > 2, 'nicht gefahren: ' .. to.y)
  local lit = {}
  for name, v in pairs(to.zones) do if v > 0 then lit[#lit + 1] = name end end
  return {button=button, from={from.x, from.y, from.z}, to={to.x, to.y, to.z}, lit=lit}
end
if p.walk then -- hält die Taste W gedrückt und meldet den Weg
  local way = {}
  g.input({actions={{type='key_down', key='W'}}})
  for _ = 1, 12 do g.step(30) local s = st() way[#way + 1] = string.format('%.1f %.1f', s.x, s.z) end
  g.input({actions={{type='key_up', key='W'}}})
  return way
end
local s, lit = st(), {}
for name, v in pairs(s.zones) do if v > 0 then lit[#lit + 1] = name end end
return {seed=s.seed, x=s.x, y=s.y, z=s.z, lit=lit}
