-- Legt ein Menü in der geöffneten Stage an oder erneuert es.
-- Aufruf: tools/build_menu.sh
local p = kaiju.params()
local s = kaiju.stage.current()
for _, e in ipairs(s:find('Menu')) do
  if e.name == 'Menu' then e:delete() end
end
for _, e in ipairs(s:find('Music')) do
  if e.name == 'Music' then e:delete() end
end
s:create('entity', {name='Menu', components={['game.Menu']={
  Pause=p.pause, Stage=p.stage,
  Screen='Content/UI/' .. p.screen .. '.kui', Options='Content/UI/OptionsMenu.kui',
  NewGame=not p.pause and 'Content/UI/NewGameMenu.kui' or nil,
  Death=p.pause and 'Content/UI/DeathMenu.kui' or nil, Again=p.pause and 'Content/Main.stage' or nil,
  Credits=not p.pause and 'Content/UI/Credits.kui' or nil,
  CreditsMusic=not p.pause and 'Content/Music/Credits.ogg' or nil}}})
s:create('entity', {name='Music', components={['game.Music']={Track='Content/Music/' .. p.music .. '.ogg'}}})
s:save()
return s:summary()
