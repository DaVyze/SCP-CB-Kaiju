-- Auf einer Kugel um das Leuchtglas fällt der Lichtschein zum Rand hin ab.
local d = kaiju.material.open{preset='unlit'}
local edits = {
  {op='settings', settings={name='room_lamp_glow', blend='additive'}},
  {op='set', id='tint', value={1,0.94,0.88}},
  {op='set', id='opacity', value=0.36},
  {op='node.add', node={id='N', op='normal'}},
  {op='node.add', node={id='V', op='view'}},
  {op='node.add', node={id='angle', op='dot', args={'N','V'}}},
  {op='node.add', node={id='front', op='saturate', args={'angle'}}},
  {op='node.add', node={id='falloff', op='const', type='float', value={10}}},
  {op='node.add', node={id='halo', op='pow', args={'front','falloff'}}},
  {op='connect', target='coverage', pin='a', source='halo'},
  -- Additiv nutzt Kaiju nur RGB. Den Verlauf im Farbkanal mitgeben.
  {op='node.add', node={id='glow', op='mul', args={'baseColor','coverage'}}},
  {op='connect', target='@output', pin='color', source='glow'},
  {op='arrange'},
}
kaiju.material.patch{revision=d.revision, edits=edits}
assert(kaiju.material.validate{}.valid)
kaiju.material.profile{}
return kaiju.material.save{path='Content/Materials/room_lamp_glow.material'}
