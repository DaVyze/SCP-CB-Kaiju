-- Legt ein Menü in der geöffneten Stage an oder erneuert es.
-- Aufruf: tools/build_menu.sh
local p = kaiju.params()
local s = kaiju.stage.current()
for _, e in ipairs(s:find('Menu')) do
  if e.name == 'Menu' then e:delete() end
end
s:create('entity', {name='Menu', components={['game.Menu']={
  Pause=p.pause, Stage=p.stage,
  Screen='Content/UI/' .. p.screen .. '.kui', Options='Content/UI/OptionsMenu.kui'}}})
s:save()
return s:summary()
