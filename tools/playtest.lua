-- Prüft das laufende Spiel mit simulierten Eingaben. Aufruf: tools/playtest.sh
local g = kaiju.game
local function st() return g.state().gameplay end
local log = {}
local function check(name, ok, detail)
  assert(ok, name .. ': ' .. tostring(detail))
  log[#log + 1] = name
end

g.step(30)
local a = st()
check('steht auf dem Boden', math.abs(a.y - 0.295) < 0.03, a.y)

check('alle Lampen wirken', a.clustered, a.clustered)
check('Hochrechnung passt zur Stufe', math.abs(a.renderScale - ({[0]=0, 0.5, 0.77, 1})[a.rayTracing]) < 0.001, a.renderScale)
check('Schärfung nur mit Upscaler', a.sharpened == (a.renderScale > 0), a.sharpened)
check('Umgebungslicht an', a.ambient, a.ambient)
check('Ton über OpenAL', a.audio:lower():find('openal'), a.audio)

g.hold('W', 120)
local b = st()
check('läuft vorwärts', a.z - b.z > 1.5 and math.abs(b.x - a.x) < 0.05, b.z)
check('macht Schritte', b.steps > a.steps, b.steps)
check('bleibt im Raum', b.y > 0.2 and b.y < 0.5, b.y)

g.input({actions={{type='key_down', key='LeftShift'}}})
g.hold('S', 60)
local c = st()
check('sprintet', c.stamina < b.stamina and c.z - b.z > 1, c.stamina)
check('atmet noch ruhig', c.breaths == 0, c.breaths)
g.hold('W', 180)
check('keucht unter halber Ausdauer', st().stamina < 50 and st().breaths > 0, st().stamina)
g.input({actions={{type='key_up', key='LeftShift'}}})
g.hold('S', 60)

g.input({actions={{type='key_down', key='Space'}}})
g.step(20)
check('Augen zu', st().darkness == 1, st().darkness)
g.step(60)
check('Augen bleiben zu', st().darkness == 1, st().darkness)
g.input({actions={{type='key_up', key='Space'}}})
g.step(20)
check('Augen wieder offen', st().darkness == 0, st().darkness)

check('Rand frei im Stehen', st().sneakEdge == 0, st().sneakEdge)
g.press('LeftCtrl')
g.step(90)
check('geduckt', st().crouch > 0.9, st().crouch)
check('Rand dunkel beim Schleichen', st().sneakEdge > 0.9, st().sneakEdge)

g.hold('S', 600)
local d = st()
check('Tür hält auf', d.z < 4 and d.y > 0.2, d.z)

local loop = g.audio{id='Vorraum_Ambience_00'}
check('Umgebungston läuft', loop.sources[1].playing, 'steht')
return {ok=log, player=d, mixer=loop.mixer}
