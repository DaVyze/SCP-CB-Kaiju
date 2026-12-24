-- Importiert eine Datei oder erneuert ein vorhandenes Modell mit derselben ID.
local p = kaiju.params()
for _, a in ipairs(kaiju.assets.list('*')) do
  if a.path == p.path then
    local r = {id=a.id, source=p.source}
    local plan = kaiju.assets.plan_reimport(r)
    assert(plan.canApply, p.path .. ' lässt sich nicht erneuern, Flächen haben sich geändert')
    r.revision = plan.revision
    return kaiju.assets.reimport(r)
  end
end
p.revision = kaiju.assets.plan_import(p).revision
return kaiju.assets.import(p)
