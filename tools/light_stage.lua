-- Licht und Nebel der Stage. Aufruf: tools/build_stage.sh
local p = kaiju.params()
-- sky: Kaiju erlaubt höchstens 16. Mal 0.005 aus src/game_host ergibt das Umgebungslicht 0.08.

-- Innenraum: schwaches Umgebungslicht statt Himmel, wie AmbientLight im Original.
-- Kein Nebel: Kaijus Atmosphäre würde das Umgebungslicht überschreiben.
local sneak
for _, a in ipairs(kaiju.assets.list('*')) do
  if a.path == 'Content/Materials/sneak_edge.material' then sneak = a.id end
end
kaiju.render.configure{
  stage=true,
  skylight={mode='static', indoor=1, outdoor=1, intensity=p.sky, color={1, 0.93, 0.9}},
  -- Nur das Mondlicht an der Oberfläche braucht diese Schatten. Ohne memoryMiB
  -- übergeht Kaiju die übrigen Werte, dann kosten sie doppelt so viel. Weiter als 60 m
  -- sieht man dort nicht.
  shadows={near=15, distance=60, memoryMiB=64, cache=true, stable=true},
  reflections={enabled=false},
  atmosphere={enabled=false},
  post={enabled=true, exposure=0.5, contrast=1.05, saturation=0.9, vignette=0.25,
    bloom=p.stage == 'Intro' and 0.55 or 0, threshold=p.stage == 'Intro' and 1.2 or 1,
    -- Gleicht die Weichheit des Upscalers aus, ohne ihn schaltet das Spiel sie ab.
    passes={{id='upscaler', effect='sharpen', params={amount=0.5}},
      -- Rand beim Schleichen, die Stärke steuert die Komponente game.SneakEdge.
      {id='sneak', effect='cameraEffect', asset=assert(sneak, 'Kameraeffekt fehlt'), disabled=true, params={mix=1}}}},
}

kaiju.render.save{}
return true
