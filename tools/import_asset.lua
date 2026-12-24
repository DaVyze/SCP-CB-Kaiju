local p = kaiju.params()
local plan = kaiju.assets.plan_import(p)
p.revision = plan.revision
return kaiju.assets.import(p)
