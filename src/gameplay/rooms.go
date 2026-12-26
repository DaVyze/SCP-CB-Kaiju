package gameplay

import (
	"kaijuengine.com/box3d"
	"slices"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

// roomPart is a room or a door with the zones it can be seen from. Kaiju draws
// everything in front of the camera, also behind walls, and the browser needs a
// call for each object. So rooms behind closed doors are not drawn. They keep
// their collision, sounds and components.
type roomPart struct {
	root   *engine.Entity
	zones  []int
	hidden bool
	item   *ItemState // for an item, whose zones follow it
	at     box3d.Vec3 // where the item was when the zones were set
}

// drawAllRooms switches the hiding off to compare pictures, see playtest_start.go.
var drawAllRooms bool

// showRooms draws the parts with a reachable zone, all of them without reach.
func showRooms(parts []roomPart, reach []float64) {
	for i := range parts {
		p := &parts[i]
		hide := reach != nil
		for _, z := range p.zones {
			hide = hide && reach[z] == 0
		}
		if hide != p.hidden {
			p.hidden = hide
			draw(p.root, !hide)
		}
	}
}

func draw(e *engine.Entity, on bool) {
	for _, data := range e.NamedData("ShaderData") {
		if d, ok := data.(rendering.DrawInstance); ok && on {
			d.Activate()
		} else if ok {
			d.Deactivate()
		}
	}
	for _, child := range e.Children {
		draw(child, on)
	}
}

// doorZones gives the zones in front of and behind a door.
func doorZones(zones []zoneBox, pos, depth matrix.Vec3) (near []int) {
	step, up := depth.Scale(.4), matrix.NewVec3(0, .5, 0)
	for _, p := range []matrix.Vec3{pos.Add(step), pos.Subtract(step)} {
		if z := zoneAt(zones, p.Add(up)); z >= 0 {
			near = append(near, z)
		}
	}
	return near
}

// wholeRooms adds the other zones of the rooms the given zones belong to.
func wholeRooms(rooms []roomPart, zones []int) []int {
	all := slices.Clone(zones)
	for _, r := range rooms {
		if slices.ContainsFunc(zones, func(z int) bool { return slices.Contains(r.zones, z) }) {
			for _, z := range r.zones {
				if !slices.Contains(all, z) {
					all = append(all, z)
				}
			}
		}
	}
	return all
}

// follow finds the zones of an item that was moved. One that is in the bag or
// gone has none, so it is not drawn.
func (p *roomPart) follow(rooms []roomPart, zones []zoneBox) {
	at := p.item.Pos
	if p.item.Held || p.item.Gone {
		at = box3d.Vec3{Y: float32(farAway.Y())}
	}
	if at == p.at {
		return
	}
	p.at, p.zones = at, nil
	if z := zoneAt(zones, engineVector(at)); z >= 0 {
		p.zones = wholeRooms(rooms, []int{z})
	}
}

// doorGap tells how much light passes a door, from 0 to 1. A door that is about
// to open counts as open, so that the room behind it is there in time.
func doorGap(fraction float64, open bool, full float32) float64 {
	gap := min(fraction/float64(full), 1)
	if open {
		return max(gap, 1e-6)
	}
	return gap
}
