-- Klickt sich durch Start-, Pausen- und Optionsmenü.
-- Aufruf: STAGE=Start tools/playtest.sh tools/playtest_menu.lua
local g = kaiju.game
local log = {}
local function check(name, ok, detail)
  assert(ok, name .. ': ' .. tostring(detail))
  log[#log + 1] = name
end
local function control(path)
  for _, c in ipairs(g.ui{limit=100}.controls or {}) do
    if c.path == 'root/panel/' .. path and c.active then return c end
  end
end
local function wait(name, test)
  for _ = 1, 300 do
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
local function playing() local s = g.state().gameplay return s.x and s end
local function key(k) g.input({actions={{type='key_press', key=k}}}) end

g.resume()
wait('Startmenü', function() return control('new') end)
check('Laden ausgegraut', control('load').disabled)
for _ = 1, 40 do g.state() end -- Klicks zählen erst nach dem ersten Aufbau
click('options')
click('back')
wait('Optionen im Startmenü', function() return control('new') end)

for round = 1, 3 do
  click('new')
  wait('Spiel läuft ' .. round, playing)
  check('Menü ist weg', not control('new'))
  -- Raytracing wechselt erst nach einem Neustart, der Maßstab also auch
  check('Bildmaßstab bleibt', math.abs(playing().renderScale - 0.67) < 0.001, playing().renderScale)
  key('Escape')
  wait('Pausenmenü', function() return control('resume') end)
  check('Speichern und Laden ausgegraut', control('save').disabled and control('load').disabled)
  check('Spiel steht', g.state().simulation.paused)
  local before = playing()
  key('W')
  check('Spieler steht', playing().z == before.z)

  key('Escape')
  wait('Escape setzt fort', function() return not control('resume') and not g.state().simulation.paused end)
  key('Escape')
  click('options')
  click('vsyncRow/vsync')
  wait('VSync umgeschaltet', function() return g.state().gameplay.vsync == (round % 2 == 0) end)
  local ray = control('rayRow/ray')
  for level = 0, 3 do -- jede Stufe des Reglers anklicken
    g.input({actions={{type='mouse_move', x=ray.x - 120 + 80 * level, y=ray.y}, {type='mouse_down', button='left'}}})
    g.input({actions={{type='mouse_up', button='left'}}})
    wait('Raytracing Stufe ' .. level, function() return g.state().gameplay.rayTracing == level end)
  end
  local v = control('volumeRow/volume')
  local x = round % 2 == 1 and v.x + 60 or v.x - 60
  g.input({actions={{type='mouse_move', x=x, y=v.y}, {type='mouse_down', button='left'}}})
  g.input({actions={{type='mouse_up', button='left'}}})
  local vol = g.state().gameplay.volume
  check('Lautstärke geändert', (round % 2 == 1) == (vol > 0.5), vol)
  check('Lautstärke wirkt', math.abs(g.audio{}.mixer.sound - vol) < 0.01, g.audio{}.mixer.sound)
  key('Escape')
  wait('zurück zur Pause', function() return control('resume') end)
  click('start')
  wait('Startbildschirm', function() return control('new') end)
  check('Raum ist entladen', #(g.list({query='Player'}).entities or g.list({query='Player'})) == 0)
end
click('new')
wait('Spiel läuft', playing)
key('Escape')
wait('Pausenmenü', function() return control('resume') end)
click('resume')
wait('Fortsetzen', function() return not control('resume') end)
return {ok=log, count=#log}
