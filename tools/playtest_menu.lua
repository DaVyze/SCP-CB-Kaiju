-- Klickt sich durch Start-, Pausen- und Optionsmenü.
-- Aufruf: STAGE=Start tools/playtest.sh tools/playtest_menu.lua
-- Kaiju erlaubt 30 Sekunden. Ist der Rechner beschäftigt, jede Runde einzeln: --params '{"first":1,"last":1}'
-- Runde 2 braucht OPTIONS='{"danger":1,"vsync":false}', Runde 3 OPTIONS='{"danger":1,"vsync":true}'.
local g = kaiju.game
local p = kaiju.params() or {}
local log = {}
local function check(name, ok, detail)
  assert(ok, name .. ': ' .. tostring(detail))
  log[#log + 1] = name
end
local function control(path)
  for _, c in ipairs(g.ui{limit=200}.controls or {}) do
    if c.path == 'root/panel/' .. path and c.active then return c end
  end
end
local function wait(name, test, tries)
  for _ = 1, tries or 300 do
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
local function track(name, id, before) -- wartet auf id oder auf ein anderes Stück als before
  wait('Musik: ' .. name, function()
    local s = g.state().gameplay
    return s.trackGain > 0.9 and (not id or s.track == id) and s.track ~= before
  end, 40000) -- Musik blendet nach echter Zeit, nicht nach Bildern
  local s = g.state().gameplay
  check('eine Stimme bei ' .. name, g.audio{}.mixer.musicVoices == 1, g.audio{}.mixer.musicVoices)
  return s.track
end
local function key(k) g.input({actions={{type='key_press', key=k}}}) end

g.resume()
wait('Startmenü', function() return control('new') end)
check('Laden ausgegraut', control('load').disabled)
for _ = 1, 40 do g.state() end -- Klicks zählen erst nach dem ersten Aufbau
local menuTrack = track('Startmenü')
click('options')
click('back')
wait('Optionen im Startmenü', function() return control('new') end)
click('credits')
wait('Credits offen', function() return not control('new') and control('back') end)
local creditsTrack = track('Credits', nil, menuTrack)
click('back')
wait('Credits geschlossen', function() return control('new') end)
track('wieder Startmenü', menuTrack)

local lastSeed
for round = p.first or 1, p.last or 3 do
  click('new')
  wait('Seite für ein neues Spiel', function() return control('seedRow/seed') end)
  if round == 1 then
    click('back')
    click('new')
    -- Ein U gibt es in Seeds nicht: Der Start wartet, bis der Seed stimmt.
    click('seedRow/seed')
    wait('Seed hat den Fokus', function() local c = control('seedRow/seed') return c and c.focused end)
    g.input({actions={{type='type_text', text='U'}}})
    click('start')
    for _ = 1, 60 do g.state() end
    check('falscher Seed startet nicht', control('start') and not playing())
    click('seedRow/reroll')
    local d = control('dangerRow/danger')
    for step = 1, 2 do -- erst Angsthase, dann Explorer, voreingestellt ist Normal
      g.input({actions={{type='mouse_move', x=d.x - 240 + 120 * step, y=d.y}, {type='mouse_down', button='left'}}})
      g.input({actions={{type='mouse_up', button='left'}}})
      for _ = 1, 5 do g.state() end
    end
  end
  click('start')
  wait('Spiel läuft ' .. round, playing)
  local seed = playing().seed
  check('Seed ' .. tostring(seed), seed and #seed == 14 and seed ~= lastSeed, seed)
  check('Explorer bleibt gewählt', playing().danger == 1, playing().danger)
  lastSeed = seed
  check('Menü ist weg', not control('new'))
  if round == 1 then check('drei Stücke', track('Intro', nil, menuTrack) ~= creditsTrack) end
  local lit = playing()
  check('jede Lampe leuchtet einmal', lit.lamps > 0 and lit.lamps == lit.lampPlaces, lit.lamps .. ' Lampen an ' .. lit.lampPlaces .. ' Stellen')
  -- Raytracing wechselt erst nach einem Neustart, der Maßstab also auch
  check('Bildmaßstab bleibt', math.abs(playing().renderScale - 0.77) < 0.001, playing().renderScale)
  key('Escape')
  wait('Pausenmenü', function() return control('resume') end)
  check('Speichern geht, Laden noch nicht', not control('save').disabled and control('load').disabled)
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
  wait('VSync wirkt', function() return g.state().gameplay.vsyncActive == (round % 2 == 0) end)
  for step = 1, 3 do -- einmal durch alle Plätze der Anzeigen
    click('metersRow/meters')
    wait('Anzeigen Platz ' .. step % 3, function() return g.state().gameplay.meters == step % 3 and control('metersRow/meters') end)
  end
  local before = g.state().gameplay.language
  click('languageRow/language')
  wait('Sprache wechselt', function() return g.state().gameplay.language ~= before and control('languageRow/language') end)
  click('languageRow/language')
  wait('Sprache wieder zurück', function() return g.state().gameplay.language == before and control('languageRow/language') end)
  local scale = g.state().gameplay.renderScale
  check('Upscaler an', scale > 0, scale)
  click('upscalerRow/upscaler')
  wait('Upscaler sofort aus', function() local s = g.state().gameplay return not s.upscaler and s.renderScale == 0 and not s.sharpened end)
  click('upscalerRow/upscaler')
  wait('Upscaler wieder an', function() local s = g.state().gameplay return s.renderScale == scale and s.sharpened end)
  -- Vollbild und zurück, die Fenstergröße muss danach wieder stimmen
  local w, h = g.state().window.width, g.state().window.height
  -- Kaiju zeichnet erst 0,12 Sekunden nach der letzten Größenänderung wieder
  local function drawn(s) return s.framebuffer.width == s.window.width and s.framebuffer.height == s.window.height end
  click('fullscreenRow/fullscreen')
  wait('Vollbild', function() local s = g.state() return s.gameplay.fullscreen and s.window.width > w and drawn(s) end, 8000)
  click('fullscreenRow/fullscreen')
  wait('wieder Fenster', function() local s = g.state() return not s.gameplay.fullscreen and s.window.width == w and s.window.height == h and drawn(s) end, 8000)
  local base = g.state().gameplay.exposure / g.state().gameplay.brightness
  check('Helligkeit rechnet von der Stage aus', math.abs(base - 0.5) < 0.001, base)
  local b = control('brightnessRow/brightness')
  g.input({actions={{type='mouse_move', x=b.x + 80 - 40 * round, y=b.y}, {type='mouse_down', button='left'}}})
  g.input({actions={{type='mouse_up', button='left'}}})
  wait('Helligkeit wirkt', function()
    local s = g.state().gameplay
    return math.abs(s.exposure - 0.5 * s.brightness) < 0.001 and (round == 1) == (s.brightness > 1) and (round == 3) == (s.brightness < 1)
  end)
  local ms = control('mouseRow/mouse')
  g.input({actions={{type='mouse_move', x=ms.x + 60, y=ms.y}, {type='mouse_down', button='left'}}})
  g.input({actions={{type='mouse_up', button='left'}}})
  check('Maus schneller', g.state().gameplay.mouse > 1.5, g.state().gameplay.mouse)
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
  local mv = control('musicRow/music')
  g.input({actions={{type='mouse_move', x=round % 2 == 1 and mv.x - 60 or mv.x + 60, y=mv.y}, {type='mouse_down', button='left'}}})
  g.input({actions={{type='mouse_up', button='left'}}})
  local music = g.state().gameplay.musicVolume
  check('Musik geändert', (round % 2 == 1) == (music < 0.5), music)
  check('nur Musik wirkt', math.abs(g.audio{}.mixer.music - music) < 0.01 and math.abs(g.audio{}.mixer.sound - vol) < 0.01, g.audio{}.mixer.music)
  key('Escape')
  wait('zurück zur Pause', function() return control('resume') end)
  click('start')
  wait('Startbildschirm', function() return control('new') end)
  if round == 1 then track('zurück im Startmenü', menuTrack) end
  check('Raum ist entladen', #(g.list({query='Player'}).entities or g.list({query='Player'})) == 0)
end
click('new')
click('start')
wait('Spiel läuft', playing)
key('Escape')
wait('Pausenmenü', function() return control('resume') end)
click('resume')
wait('Fortsetzen', function() return not control('resume') end)
return {ok=log, count=#log}
