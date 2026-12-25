-- Legt ein beleuchtetes, im Material Studio bearbeitbares Material an.
-- Aufruf: tools/build_materials.sh
local p = kaiju.params()
local d = kaiju.material.open{preset='pbr'}
local function texture(path)
  for _, a in ipairs(kaiju.assets.list('*')) do
    if a.path == path then return a.id end
  end
  error('Textur nicht importiert: ' .. path)
end
local edits = {
  {op='settings', settings={name=p.name, blend=p.blend}},
  {op='set', id='tint', value=p.tint},
  {op='set', id='metallic', value=0},
  {op='set', id='roughness', value=0.8},
}
if p.glow then -- leuchtet von selbst, zum Beispiel eine Glühbirne
  edits[#edits + 1] = {op='set', id='emissiveMap', asset=p.glowMap and texture(p.glowMap) or 'square.png'}
  edits[#edits + 1] = {op='set', id='emissive', value=p.glow}
end
if p.texture ~= '' then
  edits[#edits + 1] = {op='set', id='baseMap', asset=texture(p.texture)}
end
kaiju.material.patch{revision=d.revision, edits=edits}
return kaiju.material.save{path=p.path}
