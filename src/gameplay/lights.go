package gameplay

import (
	"cmp"
	"game/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine_entity_data/engine_entity_data_light"
	"kaijuengine.com/matrix"
	"slices"
)

// LightZone is a box around a part of the building that only doors connect to
// the rest. Boxes with the same Zone name belong together. ZoneLights switches
// off the lamps of zones behind closed doors, because Kaiju's lamps shine
// through walls: ray tracing only shades a few of them, and not fully.
//
//kaiju:component game.LightZone
type LightZone struct {
	Zone string          `tip:"Name of the zone. Several boxes may share one."`
	Size matrix.Vec3     `default:"8,4,8" tip:"Size of the box around this object, in metres along the world axes."`
	Room engine.EntityId `tip:"The room this zone belongs to. It is only drawn while one of its zones can be seen."`
}

// ZoneLights controls the lamps of all light zones and hides the rooms that
// nobody can see. Ray tracing needs their walls for shadows, so it draws them all.
//
//kaiju:component game.ZoneLights
type ZoneLights struct {
	Gap       float32 `default:"0.3" clamp:"0.3,0.01,1" tip:"How far a door must open for the full light behind it, 1 is all the way."`
	HideRooms bool    `default:"true" tip:"Do not draw rooms behind closed doors. This has no effect with ray tracing."`
	Fade      float32 `default:"2" clamp:"2,0.1,100" tip:"How fast lamps of other rooms fade when they gain or lose their shadows, in parts of their light per second."`

	lamps []zoneLamp
	zones []zoneBox
	names []string
	parts []roomPart
	rooms []roomPart // the first of them
	ready bool
}

// LitZones gives how bright the lamps of each zone are, from 0 to 1.
func LitZones(host *engine.Host) map[string]float64 { return litZones[host] }

var litZones = map[*engine.Host]map[string]float64{}

type zoneLamp struct {
	light *engine_entity_data_light.LightModule
	zone  int
	full  float32 // brightness set in the editor
	place *matrix.Transform
	home  matrix.Vec3

	shadow bool    // casts shadows in its own room, set in the editor
	now    float32 // part of the light left by shareShadows, below 0 while dark
}

// lampNeed tells how much a lamp matters where the player stands.
type lampNeed struct {
	score  float32
	here   bool // in the zone of the player
	shadow bool // casts shadows in its own room
}

type lampShare struct {
	light  float32
	shadow bool
}

// shareShadows picks the lamps that cast shadows, at most budget of them. Kaiju
// would take the nearest ones, and all others shine through walls. So lamps of
// other rooms need shadows or stay dark. They fade out before they lose their
// place. With a budget of 0 there is no ray tracing. Kaiju then draws shadow maps,
// but their bias ignores how wide a lamp shines, and ours cover the walls in
// stripes. So no lamp casts shadows, and all shine as they are.
func shareShadows(lamps []lampNeed, budget int) []lampShare {
	out := make([]lampShare, len(lamps))
	var order []int
	for i, l := range lamps {
		out[i] = lampShare{1, l.shadow && budget > 0}
		if budget > 0 && (l.shadow || !l.here) {
			order = append(order, i)
		}
	}
	if len(order) == 0 {
		return out
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(lamps[b].score, lamps[a].score) })
	next := float32(0) // the first lamp without a place
	if len(order) > budget {
		next = lamps[order[budget]].score
	}
	for place, i := range order {
		out[i].shadow = place < budget
		if !lamps[i].here && next > 0 {
			out[i].light = max(0, min(1, 2*(lamps[i].score/next-1)))
		}
	}
	return out
}

// fade moves the light towards its share, but a lamp that was dark starts there.
func (l *zoneLamp) fade(share, step float32) {
	if l.now < 0 {
		l.now = share
	}
	l.now += max(-step, min(step, share-l.now))
}

// inView is how much a lamp of another room matters by its direction: fully
// everywhere ahead and to the sides, hardly behind the back.
func inView(look, way matrix.Vec3) float32 {
	if way.Length() < .01 {
		return 1
	}
	return max(.1, min(1, 1+2*float32(matrix.Vec3Dot(look, way.Normal()))))
}

// score is the light that arrives at a distance.
func (l *zoneLamp) score(distance float32) float32 {
	d := &l.light.Data
	return l.full / (d.Constant + d.Linear*distance + d.Quadratic*distance*distance)
}

// farAway is how dark lamps move, straight down. Kaiju draws the 20 lamps nearest to the
// camera and counts dark ones too, so they would push out visible ones.
var farAway = matrix.NewVec3(0, -10000, 0)

func (l *zoneLamp) shine(share float32) {
	l.light.Data.Intensity = l.full * share
	at := l.home
	if share == 0 {
		at = at.Add(farAway)
	}
	if l.place.WorldPosition() != at {
		l.place.SetWorldPosition(at)
	}
}

type zoneBox struct {
	zone   int
	lo, hi matrix.Vec3
}

var zoneBoxes = map[*engine.Host][]placedZone{}

type placedZone struct {
	name string
	room engine.EntityId
	zoneBox
}

func (z *LightZone) Start(ctx engine.Context) {
	host, at, half := ctx.Host, ctx.Entity.Transform.WorldPosition(), z.Size.Scale(.5)
	if worldDirection(&ctx.Entity.Transform, matrix.NewVec3(1, 0, 0)).Dot(matrix.NewVec3(0, 0, 1))*2 > 1 || worldDirection(&ctx.Entity.Transform, matrix.NewVec3(-1, 0, 0)).Dot(matrix.NewVec3(0, 0, 1))*2 > 1 {
		half = matrix.NewVec3(half.Z(), half.Y(), half.X()) // the room was turned to the side
	}
	zoneBoxes[host] = append(zoneBoxes[host], placedZone{z.Zone, z.Room, zoneBox{lo: at.Subtract(half), hi: at.Add(half)}})
	ctx.Entity.OnDestroy.Add(func() { delete(zoneBoxes, host) })
}

func (z *ZoneLights) Start(ctx engine.Context) {
	host := ctx.Host
	litZones[host] = map[string]float64{}
	ctx.Entity.OnDestroy.Add(func() { delete(litZones, host) })
}

func (z *ZoneLights) setup(host *engine.Host) {
	z.ready = true
	index, rooms := map[string]int{}, map[engine.EntityId]int{}
	for _, p := range zoneBoxes[host] {
		key := p.name + string(p.room) // copies of a room have zones of the same name
		if _, ok := index[key]; !ok {
			index[key] = len(z.names)
			z.names = append(z.names, p.name)
		}
		p.zone = index[key]
		z.zones = append(z.zones, p.zoneBox)
		if room := host.EntityById(p.room); room != nil {
			if _, ok := rooms[p.room]; !ok {
				rooms[p.room] = len(z.parts)
				z.parts = append(z.parts, roomPart{root: room})
			}
			part := &z.parts[rooms[p.room]]
			part.zones = append(part.zones, p.zone)
		}
	}
	onlyRooms := z.parts
	for _, d := range Doors(host) {
		if near := doorZones(z.zones, d.Pos, d.depth); len(near) > 0 {
			z.parts = append(z.parts, roomPart{root: host.EntityById(d.id), zones: wholeRooms(onlyRooms, near)})
		}
	}
	z.rooms = onlyRooms
	for _, i := range Items(host) {
		z.parts = append(z.parts, roomPart{root: i.entity, item: i})
	}
	var visit func(e *engine.Entity)
	visit = func(e *engine.Entity) {
		for _, data := range e.NamedData("LightModule") {
			if l, ok := data.(*engine_entity_data_light.LightModule); ok {
				home := e.Transform.WorldPosition()
				if zone := zoneAt(z.zones, home); zone >= 0 {
					z.lamps = append(z.lamps, zoneLamp{light: l, zone: zone, full: l.Data.Intensity, place: &e.Transform, home: home, shadow: l.Data.CastsShadows, now: -1})
				}
			}
		}
		for _, child := range e.Children {
			visit(child)
		}
	}
	for _, root := range stageRoots[host] {
		visit(root)
	}
}

// zoneAt returns the zone around a point, or -1.
func zoneAt(zones []zoneBox, p matrix.Vec3) int {
	for _, z := range zones {
		if p.X() >= z.lo.X() && p.X() <= z.hi.X() && p.Y() >= z.lo.Y() && p.Y() <= z.hi.Y() && p.Z() >= z.lo.Z() && p.Z() <= z.hi.Z() {
			return z.zone
		}
	}
	return -1
}

// doorLink joins the zones on both sides of a door.
func doorLink(zones []zoneBox, pos, depth matrix.Vec3, open float64) (sim.Link, bool) {
	near := doorZones(zones, pos, depth)
	if len(near) < 2 || near[0] == near[1] {
		return sim.Link{}, false
	}
	return sim.Link{A: near[0], B: near[1], Open: open}, true
}

// LateUpdate runs after the doors and lifts moved, so no picture misses a room.
func (z *ZoneLights) LateUpdate(ctx engine.Context, delta matrix.Float) {
	host := ctx.Host
	player := Active(host)
	if player == nil || stageRoots[host] == nil {
		return
	}
	if !z.ready {
		z.setup(host)
	}
	for i := range z.parts {
		if z.parts[i].item != nil {
			z.parts[i].follow(z.rooms, z.zones)
		}
	}
	at := matrix.NewVec3(matrix.Float(player.Pos.X), matrix.Float(player.Pos.Y), matrix.Float(player.Pos.Z))
	here := zoneAt(z.zones, at)
	if here < 0 { // outside of all zones nothing is hidden
		for i := range z.lamps {
			z.lamps[i].light.Data.CastsShadows = z.lamps[i].shadow && shadowLamps(host) > 0
			z.lamps[i].shine(1)
		}
		showRooms(z.parts, nil)
		return
	}
	var links []sim.Link
	for _, d := range Doors(host) {
		if l, ok := doorLink(z.zones, d.Pos, d.depth, doorGap(d.Fraction(), d.Open, z.Gap)); ok {
			links = append(links, l)
		}
	}
	reach := sim.Reach(len(z.names), here, links)
	clear(litZones[host])
	for i, name := range z.names {
		litZones[host][name] = max(litZones[host][name], reach[i])
	}
	look := host.PrimaryCamera().Forward()
	var lit []*zoneLamp
	var needs []lampNeed
	for i := range z.lamps {
		l := &z.lamps[i]
		if reach[l.zone] == 0 {
			l.now = -1
			l.shine(0)
			continue
		}
		lit = append(lit, l)
		way := l.home.Subtract(at)
		score := l.score(float32(way.Length())) * float32(reach[l.zone])
		if l.zone != here {
			score *= inView(look, way)
		}
		needs = append(needs, lampNeed{score, l.zone == here, l.shadow})
	}
	for i, s := range shareShadows(needs, shadowLamps(host)) {
		l := lit[i]
		l.fade(s.light, z.Fade*float32(delta))
		l.light.Data.CastsShadows = s.shadow
		l.shine(float32(reach[l.zone]) * l.now * LampPower(host))
	}
	if !z.HideRooms || startLevel > 0 || drawAllRooms {
		reach = nil
	}
	showRooms(z.parts, reach)
}
