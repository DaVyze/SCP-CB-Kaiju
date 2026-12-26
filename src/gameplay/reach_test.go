package gameplay

import (
	"math"
	"os"
	"testing"

	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
)

// notThrough names the rooms where a locked door parts the exits on purpose,
// with the reason.
var notThrough = map[string]string{}

// endless names the rooms with copies the player never stands in, because
// LoopCorridor moves them back to the middle. The copies have open ends.
var endless = map[string]bool{"SCP970": true}

// reach finds all places a running player gets to from the starts. Lifts join
// their two cabins. Holes are the places where the player falls forever.
func reach(world box3d.WorldId, lifts [][2]box3d.Vec3, starts ...box3d.Vec3) (places, holes []box3d.Vec3) {
	const cell, stride, frames = .2, .045, 7
	seen := map[[3]int]bool{}
	visit := func(p box3d.Vec3) {
		key := [3]int{int(math.Floor(float64(p.X) / cell)), int(math.Floor(float64(p.Y) / .5)), int(math.Floor(float64(p.Z) / cell))}
		if !seen[key] && p.Y > -40 {
			seen[key] = true
			places = append(places, p)
		}
	}
	for _, p := range starts {
		p, _ = walk(world, p, vec(0, -.1, 0), 10)
		visit(p)
	}
	for i := 0; i < len(places); i++ {
		p := places[i]
		for a := range 16 {
			sin, cos := math.Sincos(float64(a) * math.Pi / 8)
			if q, ground := walk(world, p, vec(float32(cos)*stride, -.05, float32(sin)*stride), frames); ground {
				visit(q)
			} else if !box3d.WorldCastRayClosest(world, q, vec(0, -60, 0), box3d.DefaultQueryFilter()).Hit {
				holes = append(holes, q)
			}
		}
		for _, l := range lifts {
			for n := range l {
				// The other cabin can belong to another room.
				to := box3d.Add(l[1-n], vec(0, .3, 0))
				if box3d.Length(box3d.Sub(p, l[n])) < .6 && box3d.WorldCastRayClosest(world, to, vec(0, -1, 0), box3d.DefaultQueryFilter()).Hit {
					visit(to)
				}
			}
		}
	}
	return places, holes
}

// roomWorld builds a room with its extra parts and the doors nobody can open
// with a key card of this level.
// It also gives the places before its exits and the cabins of its lifts.
func roomWorld(t *testing.T, dir string, plan floorPlan, r planRoom, card int) (world box3d.WorldId, exits []box3d.Vec3, lifts [][2]box3d.Vec3) {
	t.Helper()
	place, yaw := plan.places()
	_, verts, tris := solidRoom(t, dir, r.Model)
	verts, tris = addExtras(t, dir, r, verts, tris)
	world = meshWorld(t, verts, tris)
	for _, b := range r.Blocks {
		addBox(world, matrix.NewVec3(matrix.Float(b.Pos[0]), matrix.Float(b.Pos[1]-b.Half[1]), matrix.Float(b.Pos[2])), 0, b.Half)
	}
	back := place[r.Name]
	back.Inverse()
	for _, d := range plan.Doors {
		m := place[d.Room]
		p := back.TransformPoint(m.TransformPoint(matrix.Vec3(d.Pos)))
		x, y, z := float32(p.X()), float32(p.Y()), float32(p.Z())
		near := func(a, b float32) bool { return math.Abs(float64(a-b)) < .01 }
		if near(y, 0) && (near(x, 0) && near(float32(math.Abs(float64(z))), 4) || near(z, 0) && near(float32(math.Abs(float64(x))), 4)) {
			addBox(world, p, yaw[d.Room]+d.Yaw-r.Yaw, [3]float32{leafHalf(d.Kind), doorHeight / 2, doorHalfDepth})
			exits = append(exits, vec(x*.87, .3, z*.87))
		} else if d.Room == r.Name && (d.Locked || d.Card > card) && !d.Open {
			addBox(world, p, d.Yaw, [3]float32{leafHalf(d.Kind), doorHeight / 2, doorHalfDepth})
		}
	}
	for _, e := range plan.Elevators {
		if e.Room == r.Name {
			a, b := e.Cabins[0], e.Cabins[1]
			lifts = append(lifts, [2]box3d.Vec3{vec(a[0], a[1]+.3, a[2]), vec(b[0], b[1]+.3, b[2])})
		}
	}
	return world, exits, lifts
}

// All exits of a room must lead to each other. Doors with a working button
// count as open.
func TestExitsConnected(t *testing.T) {
	dir := os.Getenv("SCPCB_DIR")
	if dir == "" {
		t.Skip("SCPCB_DIR not set")
	}
	plan := readPlan(t)
	for _, r := range plan.Rooms {
		t.Run(r.Name, func(t *testing.T) {
			world, exits, lifts := roomWorld(t, dir, plan, r, 5)
			t.Parallel()
			if len(exits) == 0 {
				return
			}
			places, holes := reach(world, lifts, exits[0])
			if len(holes) > 0 && !endless[r.Name] {
				t.Errorf("the player falls out of the room at %v", holes[0])
			}
			for _, e := range exits[1:] {
				ok := false
				for _, p := range places {
					ok = ok || box3d.Length(box3d.Sub(p, e)) < .5
				}
				if want := notThrough[r.Name] == ""; ok != want {
					t.Errorf("%d places, way from %v to %v: %v", len(places), exits[0], e, ok)
				}
			}
		})
	}
}

// The lifts must lead to more than a cabin: from the upper doors there are ways
// into the tunnel of gate A and to the guard room of gate B.
func TestSurfacesReachable(t *testing.T) {
	dir := os.Getenv("SCPCB_DIR")
	if dir == "" {
		t.Skip("SCPCB_DIR not set")
	}
	plan := readPlan(t)
	for _, r := range plan.Rooms {
		way, ok := map[string][2]box3d.Vec3{
			"Tor_A_Oberflaeche": {vec(5.2, .3, .25), vec(-15.9, -4.7, 6)},
			"Ausgang":           {vec(-21.19, 42.4, 6.8), vec(14, 38.8, -22)},
		}[r.Name]
		if !ok {
			continue
		}
		t.Run(r.Name, func(t *testing.T) {
			world, _, _ := roomWorld(t, dir, plan, r, 5)
			t.Parallel()
			places, holes := reach(world, nil, way[0])
			best := float32(math.MaxFloat32)
			if len(holes) > 0 {
				t.Errorf("the player falls out of the room at %v", holes[0])
			}
			for _, p := range places {
				best = min(best, box3d.Length(box3d.Sub(p, way[1])))
			}
			if best > .5 {
				t.Errorf("%d places, the nearest is %v m from %v", len(places), best, way[1])
			}
		})
	}
}
