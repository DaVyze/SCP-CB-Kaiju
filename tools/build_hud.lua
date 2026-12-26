-- Legt Anzeigen, Schleicheffekt und Atem des Spielers in der geöffneten Stage an oder erneuert
-- sie. Aufruf: tools/build_hud.sh
local s = kaiju.stage.current()
for _, name in ipairs{'BlinkHUD', 'Breathing', 'SneakEdge'} do
  for _, e in ipairs(s:find(name)) do
    if e.name == name then e:delete() end
  end
end
local icons = {}
for _, a in ipairs(kaiju.assets.list('*')) do
  local name = a.path:match('^Content/Textures/(%w+)%.png$')
  if name then icons[name] = a.id end
end
local function icon(name) return assert(icons[name], name .. ' fehlt') end
s:create('entity', {name='BlinkHUD', components={['game.BlinkHUD']={
  BlinkIcon=icon('blinkicon'), SprintIcon=icon('sprinticon'), SneakIcon=icon('sneakicon')}}})
s:create('entity', {name='SneakEdge', components={['game.SneakEdge']={Picture=icon('sneakedge')}}})
local breathing = s:create('entity', {name='Breathing', components={['game.Breathing']={}}})
for n = 0, 3 do
  local name = 'Breath' .. n
  s:create('sound', {name=name, parent=breathing, fields={SoundId='Content/Sounds/' .. name .. '.wav', Trigger=name, Volume=1}})
end
s:save()
return s:summary()
