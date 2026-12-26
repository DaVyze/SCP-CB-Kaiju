package gameplay

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"game/b3d"
	"game/rmesh"
	"game/roomconv"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

func vec(x, y, z float32) box3d.Vec3 { return box3d.Vec3{X: x, Y: y, Z: z} }

var destroying sync.Mutex

// meshWorld builds a world from static triangles, like converted rooms.
func meshWorld(t *testing.T, verts []box3d.Vec3, tris []int32) box3d.WorldId {
	t.Helper()
	def := box3d.DefaultWorldDef()
	world := box3d.CreateWorld(&def)
	t.Cleanup(func() {
		destroying.Lock() // rooms are tested in parallel
		defer destroying.Unlock()
		box3d.DestroyWorld(world)
	})
	bodyDef := box3d.DefaultBodyDef()
	body := box3d.CreateBody(world, &bodyDef)
	mesh := box3d.CreateMesh(&box3d.MeshDef{Vertices: verts, Indices: tris, IdentifyEdges: true}, nil)
	if mesh == nil {
		t.Fatal("no mesh")
	}
	shape := box3d.DefaultShapeDef()
	box3d.CreateMeshShape(body, &shape, mesh, vec(1, 1, 1))
	return world
}

// testRoom has a floor at y=0 and walls at x=2 and z=-2 that face inwards.
func testRoom(t *testing.T) box3d.WorldId {
	verts := []box3d.Vec3{
		vec(-2, 0, 2), vec(2, 0, 2), vec(2, 0, -2), vec(-2, 0, -2),
		vec(-2, 3, 2), vec(2, 3, 2), vec(2, 3, -2), vec(-2, 3, -2),
	}
	return meshWorld(t, verts, []int32{
		0, 1, 2, 0, 2, 3,
		2, 1, 5, 2, 5, 6,
		3, 2, 6, 3, 6, 7,
	})
}

func walk(world box3d.WorldId, pos, delta box3d.Vec3, n int) (box3d.Vec3, bool) {
	ground := false
	for range n {
		pos, ground = Move(world, pos, delta)
	}
	return pos, ground
}

func nearF(t *testing.T, name string, got, want, tol float32) {
	t.Helper()
	if float32(math.Abs(float64(got-want))) > tol || got != got {
		t.Errorf("%s = %v, want %v ±%v", name, got, want, tol)
	}
}

func TestStopsAtWall(t *testing.T) {
	p, _ := walk(testRoom(t), vec(0, .3, 0), vec(.045, 0, 0), 200)
	nearF(t, "x", p.X, 1.85, .02)
	nearF(t, "y", p.Y, .3, .02)
}

func TestSlidesAlongWall(t *testing.T) {
	p, _ := walk(testRoom(t), vec(1.8, .3, 1), vec(.03, 0, -.03), 50)
	nearF(t, "x", p.X, 1.85, .02)
	nearF(t, "z", p.Z, -.5, .1)
}

func TestCornerNoEscape(t *testing.T) {
	p, _ := walk(testRoom(t), vec(0, .3, 0), vec(.04, -.006, -.04), 300)
	nearF(t, "x", p.X, 1.85, .03)
	nearF(t, "z", p.Z, -1.85, .03)
	nearF(t, "y", p.Y, .3, .03)
}

func TestNoFallThroughOnHitch(t *testing.T) {
	p, ground := Move(testRoom(t), vec(0, 2, 0), vec(0, -10, 0))
	nearF(t, "y", p.Y, .3, .02)
	if !ground {
		t.Error("not on ground")
	}
}

func TestOnGround(t *testing.T) {
	w := testRoom(t)
	if _, ground := Move(w, vec(0, .3, 0), vec(0, 0, 0)); !ground {
		t.Error("standing player is not on ground")
	}
	if _, ground := Move(w, vec(0, 1, 0), vec(0, 0, 0)); ground {
		t.Error("floating player is on ground")
	}
}

// addDoors closes the locked doors. All others count as open.
type planRoom struct {
	Name, Model string
	Pos         [3]float32
	Yaw, Drop   float32
	Keep        []int
	Lamps       [][3]float32
	Zones       []struct {
		Name     string
		Min, Max [3]float32
	}
	Backdrops []struct{ Pos, Size [3]float32 }
	Blocks    []struct{ Pos, Half [3]float32 }
	Extras    []struct {
		Model string
		Pos   [3]float32
		Solid bool
	}
	Items []struct {
		Kind string
		Pos  [3]float32
	}
}

// open reports whether a place lies in a light zone. Places outside, like the
// surface above the exit, are still closed.
func (r planRoom) open(p box3d.Vec3) bool {
	for _, z := range r.Zones {
		if p.X >= z.Min[0] && p.X <= z.Max[0] && p.Y >= z.Min[1] && p.Y <= z.Max[1] && p.Z >= z.Min[2] && p.Z <= z.Max[2] {
			return true
		}
	}
	return len(r.Zones) == 0
}

type floorPlan struct {
	Rooms     []planRoom
	Elevators []struct {
		Room   string
		Cabins [2][3]float32
	}
	Doors, Gates []struct {
		Kind         string
		Room         string
		Card         int
		Pos          [3]float32
		Yaw          float32
		Locked, Open bool
	}
}

// leafHalf is half the width of a closed door.
func leafHalf(kind string) float32 {
	if kind == "gate" {
		return .956
	}
	return 102. / 256
}

func readPlan(t *testing.T) (plan floorPlan) {
	t.Helper()
	data, err := os.ReadFile("../../tools/rooms.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &plan); err != nil {
		t.Fatal(err)
	}
	return plan
}

func addBox(world box3d.WorldId, pos matrix.Vec3, yaw float32, h [3]float32) {
	def := box3d.DefaultBodyDef()
	def.Position = engine.PhysicsVector(pos.Add(matrix.NewVec3(0, matrix.Float(h[1]), 0)))
	def.Rotation = engine.PhysicsRotation(matrix.NewVec3(0, matrix.Float(yaw), 0))
	b := box3d.CreateBody(world, &def)
	shape := box3d.DefaultShapeDef()
	hull := box3d.MakeBoxHull(h[0], h[1], h[2])
	box3d.CreateHullShape(b, &shape, &hull.Base)
}

// places gives the way from each room into the world.
func (plan floorPlan) places() (place map[string]matrix.Mat4, yaw map[string]float32) {
	place, yaw = map[string]matrix.Mat4{}, map[string]float32{}
	for _, r := range plan.Rooms {
		m := matrix.Mat4Identity()
		m.Rotate(matrix.NewVec3(0, matrix.Float(r.Yaw), 0))
		m.Translate(matrix.Vec3(r.Pos))
		place[r.Name], yaw[r.Name] = m, r.Yaw
	}
	return place, yaw
}

// closeDoors puts every door of the plan into the space of one room. The
// doors inside the anteroom stay open where they can be opened.
func closeDoors(world box3d.WorldId, plan floorPlan, room int) {
	place, yaw := plan.places()
	here := plan.Rooms[room]
	back := place[here.Name]
	back.Inverse()
	local := func(room string, pos [3]float32) matrix.Vec3 {
		m := place[room]
		return back.TransformPoint(m.TransformPoint(matrix.Vec3(pos)))
	}
	for _, d := range plan.Doors {
		inside := here.Name == "Vorraum" && d.Room == here.Name && d.Pos[1] > 0
		border := matrix.Abs(matrix.Float(d.Pos[0])) == 4 || matrix.Abs(matrix.Float(d.Pos[2])) == 4 // the next room is not there
		if d.Open && !border || inside && !d.Locked || here.Name == "Lager" && d.Pos[0] == -.9375 {
			continue
		}
		addBox(world, local(d.Room, d.Pos), yaw[d.Room]+d.Yaw-here.Yaw, [3]float32{leafHalf(d.Kind), doorHeight / 2, doorHalfDepth})
	}
	for _, g := range plan.Gates {
		addBox(world, local(g.Room, g.Pos), yaw[g.Room]+g.Yaw-here.Yaw, [3]float32{2, 1.5, .15})
	}
}

// solidRoom reads the solid surfaces of an original room.
func solidRoom(t *testing.T, dir, model string) (room *rmesh.Room, verts []box3d.Vec3, tris []int32) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "GFX/map/"+model+".rmesh"))
	if err != nil {
		t.Fatal(err)
	}
	room, err = rmesh.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	add := func(p [3]float32) {
		q := roomconv.Pos(p)
		verts = append(verts, vec(q[0], q[1], q[2]))
	}
	faces := func(base int, ts [][3]int32) {
		for _, tr := range ts {
			for _, i := range roomconv.Tri(tr) {
				tris = append(tris, i+int32(base))
			}
		}
	}
	for _, m := range room.Meshes {
		if m.Tex[0].Kind == 3 || m.Tex[1].Kind == 3 {
			continue
		}
		base := len(verts)
		for _, v := range m.Verts {
			add(v.Pos)
		}
		faces(base, m.Tris)
	}
	for _, m := range room.Collision {
		base := len(verts)
		for _, v := range m.Verts {
			add(v)
		}
		faces(base, m.Tris)
	}
	return room, verts, tris
}

// Every room must hold a player that keeps running in every direction.
func TestOriginalRooms(t *testing.T) {
	dir := os.Getenv("SCPCB_DIR")
	if dir == "" {
		t.Skip("SCPCB_DIR not set")
	}
	plan := readPlan(t)
	for i, r := range plan.Rooms {
		t.Run(r.Name, func(t *testing.T) { testRoomHolds(t, plan, i, dir) })
	}
}

// addExtras adds the solid models that the plan puts into a room.
func addExtras(t *testing.T, dir string, r planRoom, verts []box3d.Vec3, tris []int32) ([]box3d.Vec3, []int32) {
	t.Helper()
	for _, x := range r.Extras {
		if !x.Solid {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, "GFX/map", strings.TrimPrefix(x.Model, "part_")+".b3d"))
		if err != nil {
			t.Fatal(err)
		}
		parts, err := b3d.Read(data)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range parts {
			base := int32(len(verts))
			for _, v := range p.Verts {
				q := roomconv.Pos(v.Pos)
				verts = append(verts, vec(q[0]+x.Pos[0], q[1]+x.Pos[1], q[2]+x.Pos[2]))
			}
			for _, tr := range p.Tris {
				for _, i := range roomconv.Tri(tr) {
					tris = append(tris, i+base)
				}
			}
		}
	}
	return verts, tris
}

func testRoomHolds(t *testing.T, plan floorPlan, index int, dir string) {
	r := plan.Rooms[index]
	room, verts, tris := solidRoom(t, dir, r.Model)
	verts, tris = addExtras(t, dir, r, verts, tris)
	world := meshWorld(t, verts, tris)
	closeDoors(world, plan, index)
	for _, b := range r.Blocks {
		addBox(world, matrix.NewVec3(matrix.Float(b.Pos[0]), matrix.Float(b.Pos[1]-b.Half[1]), matrix.Float(b.Pos[2])), 0, b.Half)
	}
	t.Parallel() // the worlds are built one after the other, then used at once
	bottom := verts[0].Y
	for _, v := range verts {
		bottom = min(bottom, v.Y)
	}
	points := room.Entities.Waypoints
	if len(points) == 0 {
		points = [][3]float32{{0, 66, 0}} // like CreateWaypoint for these rooms
	}
	for i, wp := range points {
		q := roomconv.Pos(wp)
		start := vec(q[0], q[1]+.3, q[2])
		if !r.open(start) || r.Name == "Ausgang" && start.Y > 46 { // the roofs are for guards
			continue // no way leads there yet
		}
		floor, ground := walk(world, start, vec(0, -.1, 0), 60)
		if !ground {
			t.Errorf("waypoint %d %v: no floor, ended at %v", i, start, floor)
			continue
		}
		for a := range 64 {
			sin, cos := math.Sincos(float64(a) * math.Pi / 32)
			p, _ := walk(world, floor, vec(float32(cos)*.045, -.05, float32(sin)*.045), 400)
			later, _ := walk(world, p, vec(0, -.1, 0), 40)
			if p.Y < bottom-.1 || p != p || later.Y < p.Y-3.9 { // nothing below stops the fall
				t.Errorf("waypoint %d, direction %d: fell from %v to %v", i, a, floor, p)
			}
		}
	}
	if r.Name == "Lager" {
		for _, forward := range []float32{.009, .018, .045} {
			for _, z := range []float32{-.8, 0, .8} {
				p, _ := walk(world, vec(-4.3, -1.3, z), vec(forward, -.006, 0), int(3.1/forward))
				if p.Y < .29 {
					t.Errorf("speed %v, z %v: stuck on the cellar stairs at %v", forward, z, p)
				}
			}
		}
	}
	if r.Name != "Vorraum" {
		return
	}
	// The stairs lead from waypoint 5 up to the walkway at waypoint 3.
	q := roomconv.Pos(room.Entities.Waypoints[5])
	p, _ := walk(world, vec(q[0], q[1]+.3, q[2]), vec(0, -.1, 0), 60)
	top := p.Y
	for a := range 64 {
		sin, cos := math.Sincos(float64(a) * math.Pi / 32)
		at := p
		for range 500 {
			at, _ = Move(world, at, vec(float32(cos)*.018, -.006, float32(sin)*.018))
			top = max(top, at.Y)
		}
	}
	if top < p.Y+1 {
		t.Errorf("cannot climb the stairs, highest point %v from %v", top, p.Y)
	}
}

// stairs climb along x from 0, each step as high and deep as given. The last
// step goes on for ten metres.
func stairs(t *testing.T, rise, tread float32, count int) box3d.WorldId {
	verts := []box3d.Vec3{vec(-3, 0, 1), vec(0, 0, 1), vec(0, 0, -1), vec(-3, 0, -1)}
	tris := []int32{0, 1, 2, 0, 2, 3}
	quad := func(a, b, c, d box3d.Vec3) {
		n := int32(len(verts))
		verts = append(verts, a, b, c, d)
		tris = append(tris, n, n+1, n+2, n, n+2, n+3)
	}
	for i := range count {
		x, y := float32(i)*tread, float32(i)*rise
		end := x + tread
		if i == count-1 {
			end += 10
		}
		quad(vec(x, y, 1), vec(x, y+rise, 1), vec(x, y+rise, -1), vec(x, y, -1))
		quad(vec(x, y+rise, 1), vec(end, y+rise, 1), vec(end, y+rise, -1), vec(x, y+rise, -1))
	}
	return meshWorld(t, verts, tris)
}

func TestClimbsStairs(t *testing.T) {
	// The storage cellar has steps of 0.125 by 0.196 metres.
	for name, forward := range map[string]float32{"sneaking": .009, "walking": .018, "running": .045} {
		p, ground := walk(stairs(t, .125, .196, 12), vec(-.5, .3, 0), vec(forward, -.006, 0), int(4/forward))
		if p.Y < 1.75 || p.X < 2.5 || !ground {
			t.Errorf("%s: stuck at %v, ground %v", name, p, ground)
		}
	}
}

func TestDoesNotClimbHighSteps(t *testing.T) {
	p, _ := walk(stairs(t, .3, .5, 2), vec(-.5, .3, 0), vec(.018, -.006, 0), 300)
	nearF(t, "x", p.X, -.15, .02)
	nearF(t, "y", p.Y, .3, .02)
}

func TestWalksDownStairs(t *testing.T) {
	p, _ := walk(stairs(t, .125, .196, 12), vec(3, 1.8, 0), vec(-.018, -.05, 0), 240)
	nearF(t, "y", p.Y, .3, .02)
}
