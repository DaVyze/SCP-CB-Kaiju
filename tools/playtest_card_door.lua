-- Prüft eine Tür mit Zugangskarte, je einmal ohne und mit. Aufruf:
-- [PLAYTEST_CARD=1] PLAYTEST_START="7.6 0.3 84.9 90" tools/playtest.sh tools/playtest_card_door.lua
local g = kaiju.game
local function st() return g.state().gameplay end
g.step(30)
local door = st().target
assert(door == 'Door_Beobachtung_Labor', 'Leser nicht erreichbar, Ziel "' .. door .. '"')
g.press('E')
g.step(5)
local s = st()
if s.card < 1 then
  local text = {de='Für diese Tür brauchst du eine Zugangskarte ab Stufe 1.', en='This door needs a key card of level 1 or higher.'}
  assert(s.message == text[s.language], s.message)
  assert(not s.doors[door].open, 'Tür geht ohne Karte auf')
else
  assert(s.doors[door].open and s.message == '', 'Tür bleibt zu: ' .. s.message)
end
return {card=s.card, open=s.doors[door].open}
