package gameplay

import (
	"game/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine_entity_data/engine_entity_data_light"
	"kaijuengine.com/matrix"
)

// LightZone is a box around a part of the building that only doors connect to
// the rest. Boxes with the same Zone name belong together. ZoneLights switches
// off the lamps of zones behind closed doors, because Kaiju's lamps shine
// through walls: ray tracing only shades the nearest lamps, and not fully.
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

	lamps []zoneLamp
	zones []zoneBox
	names []string
	parts []roomPart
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
		if _, ok := index[p.name]; !ok {
			index[p.name] = len(z.names)
			z.names = append(z.names, p.name)
		}
		p.zone = index[p.name]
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
	var visit func(e *engine.Entity)
	visit = func(e *engine.Entity) {
		for _, data := range e.NamedData("LightModule") {
			if l, ok := data.(*engine_entity_data_light.LightModule); ok {
				home := e.Transform.WorldPosition()
				if zone := zoneAt(z.zones, home); zone >= 0 {
					z.lamps = append(z.lamps, zoneLamp{l, zone, l.Data.Intensity, &e.Transform, home})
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
func (z *ZoneLights) LateUpdate(ctx engine.Context, _ matrix.Float) {
	host := ctx.Host
	player := Active(host)
	if player == nil || stageRoots[host] == nil {
		return
	}
	if !z.ready {
		z.setup(host)
	}
	at := matrix.NewVec3(matrix.Float(player.Pos.X), matrix.Float(player.Pos.Y), matrix.Float(player.Pos.Z))
	here := zoneAt(z.zones, at)
	if here < 0 { // outside of all zones nothing is hidden
		for i := range z.lamps {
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
	for i, name := range z.names {
		litZones[host][name] = reach[i]
	}
	for i := range z.lamps {
		z.lamps[i].shine(float32(reach[z.lamps[i].zone]))
	}
	if !z.HideRooms || startLevel > 0 || drawAllRooms {
		reach = nil
	}
	showRooms(z.parts, reach)
}
