package gameplay

import (
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"game/roomconv"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine_entity_data/engine_entity_data_light"
	"kaijuengine.com/matrix"
)

func TestDoorLinksZones(t *testing.T) {
	zones := []zoneBox{
		{0, matrix.NewVec3(0, 0, 0), matrix.NewVec3(4, 3, 4)},
		{1, matrix.NewVec3(4, 0, 0), matrix.NewVec3(8, 3, 4)},
	}
	if l, ok := doorLink(zones, matrix.NewVec3(4, 0, 2), matrix.NewVec3(1, 0, 0), .5); !ok || l.A+l.B != 1 || l.Open != .5 {
		t.Errorf("door between zones: %v, %v", l, ok)
	}
	if _, ok := doorLink(zones, matrix.NewVec3(2, 0, 2), matrix.NewVec3(1, 0, 0), 1); ok {
		t.Error("a door inside a zone must not link anything")
	}
	if _, ok := doorLink(zones, matrix.NewVec3(8, 0, 2), matrix.NewVec3(1, 0, 0), 1); ok {
		t.Error("a door to the outside must not link anything")
	}
}

// Lamps go out behind closed doors, so nobody may see from one zone into
// another while the doors are shut.
func TestZonesCannotSeeEachOther(t *testing.T) {
	dir := os.Getenv("SCPCB_DIR")
	if dir == "" {
		t.Skip("SCPCB_DIR not set")
	}
	plan := readPlan(t)
	place, yaw := plan.places()
	var verts []box3d.Vec3
	var tris []int32
	var zones []zoneBox
	var names []string
	for _, r := range plan.Rooms {
		m := place[r.Name]
		_, v, i := solidRoom(t, dir, r.Model)
		base := int32(len(verts))
		for _, p := range v {
			verts = append(verts, engine.PhysicsVector(m.TransformPoint(matrix.NewVec3(matrix.Float(p.X), matrix.Float(p.Y), matrix.Float(p.Z)))))
		}
		for _, n := range i {
			tris = append(tris, n+base)
		}
		if len(r.Zones) == 0 {
			r.Zones = append(r.Zones, struct {
				Name     string
				Min, Max [3]float32
			}{r.Name, [3]float32{-4, -.2, -4}, [3]float32{4, 4, 4}})
		}
		for _, z := range r.Zones {
			a, b := m.TransformPoint(matrix.Vec3(z.Min)), m.TransformPoint(matrix.Vec3(z.Max))
			n := slices.Index(names, z.Name)
			if n < 0 {
				n = len(names)
				names = append(names, z.Name)
			}
			zones = append(zones, zoneBox{n, matrix.Vec3Min(a, b), matrix.Vec3Max(a, b)})
		}
	}
	world := meshWorld(t, verts, tris)
	for _, r := range plan.Rooms {
		for _, b := range r.Blocks {
			pos := place[r.Name].TransformPoint(matrix.NewVec3(matrix.Float(b.Pos[0]), matrix.Float(b.Pos[1]-b.Half[1]), matrix.Float(b.Pos[2])))
			addBox(world, pos, r.Yaw, b.Half)
		}
	}
	for _, d := range plan.Doors {
		m := place[d.Room]
		if !d.Open || !d.Locked { // open ones with a button can be shut
			addBox(world, m.TransformPoint(matrix.Vec3(d.Pos)), yaw[d.Room]+d.Yaw, [3]float32{leafHalf(d.Kind), .64, doorHalfDepth}) // up to the frame
		}
	}
	for _, r := range plan.Rooms {
		m := place[r.Name]
		for _, b := range r.Backdrops { // black slabs behind windows
			half := [3]float32{b.Size[0] / 2, b.Size[1] / 2, b.Size[2] / 2}
			b.Pos[1] -= half[1]
			addBox(world, m.TransformPoint(matrix.Vec3(b.Pos)), yaw[r.Name], half)
		}
	}
	for _, g := range plan.Gates {
		m := place[g.Room]
		addBox(world, m.TransformPoint(matrix.Vec3(g.Pos)), yaw[g.Room]+g.Yaw, [3]float32{2, 1.5, .15})
	}
	filter := box3d.DefaultQueryFilter()
	const few = 100 // rays through cracks nobody can look through
	// Follow free lines of sight from each lamp, all of them must end in its zone.
	for _, r := range plan.Rooms {
		m := place[r.Name]
		room, _, _ := solidRoom(t, dir, r.Model)
		lamps := r.Lamps
		for _, n := range r.Keep {
			at := roomconv.Pos(room.Entities.Lights[n].Pos)
			at[1] -= r.Drop // some are above the ceiling
			lamps = append(lamps, at)
		}
		for _, m := range room.Entities.Models {
			if strings.EqualFold(m.File, "lamp2.x") {
				lamps = append(lamps, roomconv.Pos(m.Pos))
			}
		}
		for n, at := range lamps {
			p := m.TransformPoint(matrix.Vec3(at))
			home, left := zoneAt(zones, p), 0
			if home < 0 {
				t.Errorf("%s: light %d at %v is in no zone", r.Name, n, p)
				continue
			}
			var from, to box3d.Vec3
			// A path can slip through a crack once and then go astray. A real leak
			// shows up with every sequence of random numbers.
			for try := uint64(0); try < 3 && (try == 0 || left > few); try++ {
				rnd, eye := rand.New(rand.NewPCG(1, try)), engine.PhysicsVector(p)
				left = 0
				for range 20000 {
					way := vec(rnd.Float32()-.5, (rnd.Float32()-.5)*.6, rnd.Float32()-.5)
					way = box3d.MulSV(30/box3d.Length(way), way)
					hit := box3d.WorldCastRayClosest(world, eye, way, filter)
					if !hit.Hit {
						continue // a gap, the sky behind it is black
					}
					next := box3d.Add(eye, box3d.MulSV(hit.Fraction*(.1+.88*rnd.Float32()), way))
					q := matrix.NewVec3(matrix.Float(next.X), matrix.Float(next.Y), matrix.Float(next.Z))
					if q.Y() > p.Y()+6 {
						continue // high up in a shaft
					}
					if zoneAt(zones, q) != home {
						left, from, to = left+1, eye, next
						continue
					}
					if hit.Normal.X*way.X+hit.Normal.Y*way.Y+hit.Normal.Z*way.Z < 0 {
						eye = next
					}
				}
			}
			if left > few {
				other := "no zone"
				if z := zoneAt(zones, matrix.NewVec3(matrix.Float(to.X), matrix.Float(to.Y), matrix.Float(to.Z))); z >= 0 {
					other = names[z]
				}
				t.Errorf("%s: light %d in %s sees %s %d times, for example %v from %v", r.Name, n, names[home], other, left, to, from)
			}
		}
	}
}

func TestDarkLampsLeaveTheSelection(t *testing.T) {
	var place matrix.Transform
	place.Initialize(nil)
	home := matrix.NewVec3(1, 2, 3)
	place.SetPosition(home)
	l := zoneLamp{light: &engine_entity_data_light.LightModule{}, full: 3, place: &place, home: home}
	l.shine(0)
	if l.light.Data.Intensity != 0 || place.WorldPosition().Y() > -1000 {
		t.Errorf("dark lamp: %v at %v", l.light.Data.Intensity, place.WorldPosition())
	}
	l.shine(.5)
	if l.light.Data.Intensity != 1.5 || place.WorldPosition() != home {
		t.Errorf("lit lamp: %v at %v", l.light.Data.Intensity, place.WorldPosition())
	}
}

// Only a few lamps can have shadows. A lamp of another room without them would
// shine through the wall, so it has to be dark.
func TestLampsOfOtherRoomsNeverLackShadows(t *testing.T) {
	lamps := []lampNeed{
		{score: .9, here: true, shadow: true},
		{score: .8, shadow: true},
		{score: .3, shadow: true},
		{score: .2, shadow: false}, // stray light of another room
		{score: .1, here: true, shadow: true},
		{score: .05, here: true, shadow: false},
	}
	for budget := 1; budget <= 8; budget++ {
		casting := 0
		for i, s := range shareShadows(lamps, budget) {
			if s.shadow {
				casting++
			}
			if !lamps[i].here && s.light > 0 && !s.shadow {
				t.Errorf("budget %d: lamp %d shines through walls", budget, i)
			}
			if lamps[i].here && s.light != 1 {
				t.Errorf("budget %d: lamp %d of this room is dimmed to %v", budget, i, s.light)
			}
			if lamps[i].here && !lamps[i].shadow && s.shadow {
				t.Errorf("budget %d: lamp %d must not cast shadows here", budget, i)
			}
			if budget >= 5 && s.light != 1 {
				t.Errorf("budget %d is enough, but lamp %d is dimmed to %v", budget, i, s.light)
			}
		}
		if casting > budget {
			t.Errorf("budget %d: %d lamps cast shadows", budget, casting)
		}
	}
	for i, s := range shareShadows(lamps, 0) { // without ray tracing nothing changes
		if s.light != 1 || s.shadow != lamps[i].shadow {
			t.Errorf("without shadows: lamp %d gets %+v", i, s)
		}
	}
}

// Walking changes the order of the lamps. The light must not jump then.
func TestLampsSwapSmoothly(t *testing.T) {
	last := float32(-1)
	for score := float32(.4); score < 1; score += .001 {
		s := shareShadows([]lampNeed{{score: .6, shadow: true}, {score: score, shadow: true}}, 1)
		if last >= 0 && s[1].light-last > .01 || s[1].light < last {
			t.Fatalf("the light jumps from %v to %v at %v", last, s[1].light, score)
		}
		last = s[1].light
	}
	if last != 1 {
		t.Errorf("a much stronger lamp only reaches %v", last)
	}
	l := zoneLamp{now: -1}
	if l.fade(.7, .1); l.now != .7 {
		t.Errorf("a lamp that was dark starts at %v", l.now)
	}
	if l.fade(0, .1); l.now < .59 || l.now > .61 {
		t.Errorf("one step fades to %v", l.now)
	}
}

func TestLampsBehindMatterLess(t *testing.T) {
	look := matrix.NewVec3(0, 0, -1)
	for _, c := range []struct {
		way  matrix.Vec3
		want float32
	}{{matrix.NewVec3(0, 0, -5), 1}, {matrix.NewVec3(5, 0, 0), 1}, {matrix.NewVec3(0, 0, 5), .1}, {matrix.NewVec3(0, 0, 0), 1}} {
		if got := inView(look, c.way); got != c.want {
			t.Errorf("lamp at %v counts %v, want %v", c.way, got, c.want)
		}
	}
}
