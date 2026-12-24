-- Licht und Nebel der Stage. Aufruf: tools/build_stage.sh
local p = kaiju.params()

-- Innenraum: kein Himmelslicht, dunkler Nebel (im Original 0,5 bis 6 Einheiten).
kaiju.render.configure{
  stage=true,
  skylight={mode='static', indoor=1, outdoor=1, intensity=p.sky, color={0.75, 0.85, 1}},
  reflections={enabled=false},
  atmosphere={enabled=true, strength=0, shafts=0, fogStart=0.5, fogDensity=p.fog, fogFalloff=0, fogColor={0.01, 0.01, 0.012}},
  post={enabled=true, exposure=1, contrast=1.05, saturation=0.9, vignette=0.25},
}

kaiju.render.save{}
return true
