-- Legt ein beleuchtetes, im Material Studio bearbeitbares Material an.
-- Aufruf: tools/build_materials.sh
local p = kaiju.params()
local d = kaiju.material.open{preset='pbr'}
local edits = {
  {op='settings', settings={name=p.name, blend=p.blend}},
  {op='set', id='tint', value=p.tint},
  {op='set', id='metallic', value=0},
  {op='set', id='roughness', value=0.8},
}
if p.texture ~= '' then
  local id
  for _, a in ipairs(kaiju.assets.list('*')) do
    if a.path == p.texture then id = a.id end
  end
  assert(id, 'Textur nicht importiert: ' .. p.texture)
  edits[#edits + 1] = {op='set', id='baseMap', asset=id}
end
kaiju.material.patch{revision=d.revision, edits=edits}
return kaiju.material.save{path=p.path}
