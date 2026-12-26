-- Prüft SCP-173 auf einer Zufallskarte, von "Neues Spiel" bis "Nochmal". Aufruf:
-- PLAYTEST_BREACH=1 PLAYTEST_DOORS=1 PLAYTEST_SEED=5 PLAYTEST_START="0 0.3 13.5 180" STAGE=Start tools/playtest.sh tools/playtest_scp173.lua
-- Mit --params '{"danger":1}' (Explorer) darf es nicht töten,
-- mit '{"fresh":true}' geht es nach dem Tod über das Hauptmenü weiter,
-- mit '{"danger":0}' (Angsthase) gibt es weder SCP-173 noch Stromausfall.
local g = kaiju.game
local p = kaiju.params() or {}
local log = {}
local function check(name, ok, detail) assert(ok, name .. ': ' .. tostring(detail)) log[#log + 1] = name end
local function control(path)
  for _, c in ipairs(g.ui{limit=200}.controls or {}) do
    if c.path == 'root/panel/' .. path and c.active then return c end
  end
end
local function wait(name, test)
  for _ = 1, 3000 do -- die Todesseite kommt erst nach 2,5 s
    local r = test()
    if r then log[#log + 1] = name return r end
  end
  error(name .. ': nicht eingetreten')
end
local function click(path)
  local c = wait(path .. ' sichtbar', function() return control(path) end)
  g.input({actions={{type='mouse_move', x=c.x, y=c.y}}})
  g.input({actions={{type='mouse_click', x=c.x, y=c.y, button='left'}}})
end
local function st() return g.state().gameplay end
g.resume()
wait('Startmenü', function() return control('new') end)
for _ = 1, 40 do g.state() end
click('new')
wait('Seite für ein neues Spiel', function() return control('start') end)
for _ = 1, 20 do g.state() end
if p.danger then
  local d = control('dangerRow/danger')
  g.input({actions={{type='mouse_move', x=d.x - 120 + 120 * p.danger, y=d.y}, {type='mouse_down', button='left'}}})
  g.input({actions={{type='mouse_up', button='left'}}})
end
if p.menu then for _ = 1, 30 do g.state() end return 'Menü' end
click('start')
wait('Spiel läuft', function() return st().x end)
g.pause()
g.step(10)
check('Modus', st().danger == (p.danger or 2), st().danger)
if p.danger == 0 then
  for _ = 1, 45 do
    g.step(10)
    check('Licht bleibt an', st().power == 1, st().power)
    check('kein SCP-173', st().scp173 == nil)
  end
  return {ok=#log}
end
check('erst friedlich', not st().scp173.loose and st().power == 1, st().power)
g.step(150)
check('Stromausfall', st().power == 0, st().power)
if p.dark then return st() end
g.step(260)
local s = st()
check('SCP-173 ist los', s.scp173.loose and s.power == 1, s.power)
check('nicht vor den Augen', not s.scp173.watched and s.scp173.gap > 3, s.scp173.gap)
-- Stehen bleiben: Es sucht den Spieler und schlägt beim Blinzeln zu.
local closed
local was, seen, moved, most, ticks = s.scp173, 0, 0, 0, 0
for _ = 1, p.steps or 70 do
  g.step(20)
  ticks = ticks + 20
  s = st()
  local n = s.scp173
  local d = math.sqrt((n.x - was.x) ^ 2 + (n.z - was.z) ^ 2)
  if d > 0.05 then moved = moved + 1 end
  if n.watched then seen = seen + 1 end
  most = math.max(most, d)
  was = n
  if s.dead then break end
  if p.photo and n.watched and n.gap < p.photo then return s end
  if n.watched and n.gap < 8 and not p.watch and not closed then -- Augen zu
    closed = n.gap
    g.input({actions={{type='key_down', key='Space'}}})
  end
end
g.input({actions={{type='key_up', key='Space'}}})
local info = {closed=closed, seen=seen, moved=moved, most=most, dead=s.dead, ticks=ticks, scp173=s.scp173, player={s.x, s.z}, ok=#log}
if p.danger == 1 then check('Explorer lebt', not s.dead) return info end
if p.watch then return info end
check('tot', s.dead, 'gap ' .. s.scp173.gap .. ', bewegt ' .. moved .. ', gesehen ' .. seen)
g.step(60)
check('Kamera liegt schief', st().upright < 0.5, st().upright)
if p.death then return info end
g.resume()
wait('Todesseite', function() return control('again') end)
check('Spiel steht hinter der Todesseite', g.state().simulation.paused)
if p.page then for _ = 1, 40 do g.state() end return info end
local seed = st().seed
for _ = 1, 40 do g.state() end
if p.fresh then -- über das Hauptmenü in ein neues Spiel
  click('start')
  wait('Startmenü nach dem Tod', function() return control('new') end)
  for _ = 1, 40 do g.state() end
  click('new')
  wait('Seite für das zweite Spiel', function() return control('start') end)
  for _ = 1, 20 do g.state() end
  click('start')
else
  click('again')
end
wait('neuer Versuch', function() local n = st() return n.x and not n.dead and not n.scp173.loose end)
if not p.fresh then check('gleicher Seed', st().seed == seed, st().seed) end
check('Kamera steht gerade', st().upright > 0.95, st().upright)
info.ok = #log
return info
