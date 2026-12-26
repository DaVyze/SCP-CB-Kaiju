-- Prüft die Flucht: vom Aufzug an der Oberfläche bis zur Seite "Entkommen". Aufruf:
-- PLAYTEST_START="-47.75 40.3 202.8 90" tools/playtest.sh tools/playtest_escape.lua --params '{"gate":"Tor A","keys":"AAAAAAWWWWWW"}'
-- PLAYTEST_START="49.2 42.4 178.8 180" tools/playtest.sh tools/playtest_escape.lua --params '{"gate":"Tor B","keys":"DWWWDWWWWAWWW"}'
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
g.step(20)
check('am Aufzug noch nicht entkommen', st().escaped == '', st().escaped)
for key in p.keys:gmatch('.') do
  if st().escaped == '' then g.hold(key, 60) end
end
check('entkommen', st().escaped == p.gate, st().escaped)
check('Zeit zum Umsehen', st().darkness < 0.1 and not control('credits'), st().darkness)
if p.photo then return log end
g.step(330)
check('Bild blendet aus', st().darkness > 0.2, st().darkness)
g.step(120)
g.resume()
local found
for _ = 1, 400 do
  found = control('credits')
  if found then break end
end
check('Seite erscheint', found, 'nicht da')
for _ = 1, 20 do g.state() end
return log
