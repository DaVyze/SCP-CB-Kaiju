package gameplay

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"game/rmesh"
	"game/roomconv"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

func vec(x, y, z float32) box3d.Vec3 { return box3d.Vec3{X: x, Y: y, Z: z} }

// meshWorld builds a world from static triangles, like converted rooms.
func meshWorld(t *testing.T, verts []box3d.Vec3, tris []int32) box3d.WorldId {
	t.Helper()
	def := box3d.DefaultWorldDef()
	world := box3d.CreateWorld(&def)
	t.Cleanup(func() { box3d.DestroyWorld(world) })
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
func addDoors(t *testing.T, world box3d.WorldId, file string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Doors []struct {
			Pos          [3]float32
			Yaw          float32
			Locked, Open bool
		}
	}
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	h := [3]float32{102. / 256, doorHeight / 2, doorHalfDepth}
	for _, door := range d.Doors {
		if door.Open || !door.Locked {
			continue
		}
		def := box3d.DefaultBodyDef()
		def.Position = vec(door.Pos[0], door.Pos[1]+h[1], door.Pos[2])
		def.Rotation = engine.PhysicsRotation(matrix.NewVec3(0, matrix.Float(door.Yaw), 0))
		b := box3d.CreateBody(world, &def)
		shape := box3d.DefaultShapeDef()
		hull := box3d.MakeBoxHull(h[0], h[1], h[2])
		box3d.CreateHullShape(b, &shape, &hull.Base)
	}
}

// The original room must hold a player that keeps running in every direction.
func TestOriginalRoom(t *testing.T) {
	dir := os.Getenv("SCPCB_DIR")
	if dir == "" {
		t.Skip("SCPCB_DIR not set")
	}
	data, err := os.ReadFile(filepath.Join(dir, "GFX/map/173_opt.rmesh"))
	if err != nil {
		t.Fatal(err)
	}
	room, err := rmesh.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var verts []box3d.Vec3
	var tris []int32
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
	world := meshWorld(t, verts, tris)
	addDoors(t, world, "../../tools/173_opt_doors.json")
	for i, wp := range room.Entities.Waypoints {
		q := roomconv.Pos(wp)
		start := vec(q[0], q[1]+.3, q[2])
		floor, ground := walk(world, start, vec(0, -.1, 0), 60)
		if !ground {
			t.Errorf("waypoint %d %v: no floor, ended at %v", i, start, floor)
			continue
		}
		for a := range 64 {
			sin, cos := math.Sincos(float64(a) * math.Pi / 32)
			p, _ := walk(world, floor, vec(float32(cos)*.045, -.05, float32(sin)*.045), 400)
			if p.Y < -1 || p != p {
				t.Errorf("waypoint %d, direction %d: fell from %v to %v", i, a, floor, p)
			}
		}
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
