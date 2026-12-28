-- Schirm der Hängelampe im Intro. Der Lichtkegel beginnt unter der Birne und
-- trifft den Schirm selbst nicht. Im Metall sieht man die Birne im Spiegelwinkel.
local d = kaiju.material.open{preset='pbr'}
local edits = {
  {op='settings', settings={name='room_lamp_reflector', blend='opaque'}},
  {op='set', id='metallic', value=0.85},
  {op='set', id='roughness', value=0.18},
  {op='set', id='emissive', value=0.9},
}
local texture
for _, a in ipairs(kaiju.assets.list('*')) do
  if a.path == 'Content/Textures/2_office_lamps_dif.jpg' then
    texture = a.id
  end
end
edits[#edits+1] = {op='set', id='baseMap', asset=assert(texture, 'Textur des Schirms fehlt')}
local function node(id, op, ...)
  local n = {id=id, op=op, args=select('#',...) > 0 and {...} or nil}
  if op == 'const' then n.type, n.value, n.args = 'float', {...}, nil end
  edits[#edits+1] = {op='node.add', node=n}
  return id
end
local function direct(target, pin, source)
  edits[#edits+1] = {op='connect', target=target, pin=pin, source=source}
end
-- Nur die Innenseite des Schirms hat nach unten gerichtete Normalen.
local zero = node('zero','const',0)
local inside = node('inside','step',node('ny','y',node('localNormal','object_normal')),zero)
direct('metalness','a',inside)
direct('perceptualRoughness','a',node('finish','mix',node('paint','const',0.8),'roughness',inside))
direct('perceptualRoughness','b','rough')
-- Die Lampen hängen senkrecht. Die Spiegelrichtung zur Birne ergibt sich
-- aus dem Abstand zur Achse und der Höhe des jeweiligen Punkts im Schirm.
local normal, view = node('N','normal'), node('V','view')
local ray = node('ray','reflect',node('incident','mul',view,node('negative','const',-1)),normal)
local pos = node('point','position')
local radius = node('radius','length',node('xz','vec2',node('px','x',pos),node('pz','z',pos)))
local dy = node('dy','sub',node('bulbHeight','const',0.054),node('py','y',pos))
-- Der horizontale Anteil der Normalen weist zur Lampenachse.
local function horizontal(prefix, v)
  return node(prefix,'vec2',node(prefix..'X','x',v),node(prefix..'Z','z',v))
end
local axis = horizontal('axis',normal)
-- Auf der flachen Oberseite hat die Normale keinen horizontalen Anteil.
local divisor = node('divisor','max',node('axisLength','length',axis),node('epsilon','const',0.0001))
local inward = node('inward','div',axis,divisor)
local along = node('along','dot',inward,horizontal('horizontalRay',ray))
local reflected = node('reflected','vec2',along,node('verticalRay','y',ray))
local bulb = node('bulb','normalize',node('offset','vec2',radius,dy))
local cosine = node('cosine','saturate',node('alignment','dot',reflected,bulb))
local shine = node('shine','pow',cosine,node('focus','const',14))
local light = node('light','add',shine,node('scatter','const',0.1))
local mask = node('mask','mul',inside,light)
direct('radiance','a',node('reflection','mul','mapRGB',mask))
edits[#edits+1] = {op='arrange'}
kaiju.material.patch{revision=d.revision, edits=edits}
assert(kaiju.material.validate{}.valid)
kaiju.material.profile{}
return kaiju.material.save{path='Content/Materials/room_lamp_reflector.material'}
