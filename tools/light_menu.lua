-- Schaltet den Himmel der Stage Start ab. Im Browser läge er sonst grau hinter den Optionen.
-- Aufruf: tools/build_menu.sh
kaiju.render.configure{stage=true, skylight={mode='static', intensity=0}, atmosphere={enabled=false}}
kaiju.render.save{}
return true
