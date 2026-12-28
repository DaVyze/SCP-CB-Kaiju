-- Prüft das verschlossene Tor der Sackgasse und die Meldung seines Kartenlesers.
-- Aufruf: PLAYTEST_START="-9.8125 0.3 27.35 180" tools/playtest.sh tools/playtest_card_reader.lua
local g = kaiju.game
local function st() return g.state().gameplay end
g.step(30)
assert(st().target == 'Door_Sackgasse_Tor', 'Leser nicht erreichbar, Ziel "' .. st().target .. '"')
g.press('E')
g.step(5)
local s = st()
local text = {de='Das Tor ist verschlossen. Das Lesegerät verlangt eine Zugangskarte.', en='The gate is locked. The reader asks for a key card.'}
assert(s.message == text[s.language], s.message)
assert(not s.doors.Door_Sackgasse_Tor.open, 'Tor ist offen')
return s.message
