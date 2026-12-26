package gameplay

import (
	"math"
	"testing"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
)

// statueHall is two rooms of ten by six metres. A wall at x=0 with a doorway
// around z=0 parts them. The door does not block, tests add its leaves.
func statueHall(t *testing.T) (box3d.WorldId, *DoorState) {
	world := meshWorld(t, []box3d.Vec3{vec(-20, 0, -20), vec(-20, 0, 20), vec(20, 0, 20), vec(20, 0, -20)}, []int32{0, 1, 2, 0, 2, 3})
	for _, z := range []matrix.Float{-1.7, 1.7} {
		addBox(world, matrix.NewVec3(0, 0, z), 0, [3]float32{.1, 1.5, 1.3})
	}
	for _, z := range []matrix.Float{-3, 3} {
		addBox(world, matrix.NewVec3(0, 0, z), 0, [3]float32{10, 1.5, .1})
	}
	door := &DoorState{Door: sim.NewDoor(false), Pos: matrix.NewVec3(0, 0, 0), halfWidth: .4, halfDepth: .06,
		across: matrix.NewVec3(0, 0, 1), depth: matrix.NewVec3(1, 0, 0)}
	return world, door
}

func newStatue(world box3d.WorldId, at box3d.Vec3, doors ...*DoorState) *Statue {
	points := []placedWaypoint{{vec(-8, .3, 0), true}, {vec(-4, .3, 2), true}, {vec(4, .3, 2), true}, {vec(8, .3, 0), true}}
	return &Statue{SCP173: SCP173{Speed: 20, KillRange: .65, Sight: 10, DoorSeconds: 1, WaitSeconds: 1, DoorChance: 1, Hunt: 1, FarAway: 12, MoveUp: 1, Nearest: 3, Farthest: 20, Width: .4, Height: 1},
		Pos: at, Loose: true, net: newWayNet(world, points, doors), rand: func() float64 { return .4 }}
}

// eyes looks from a place along the x axis, to +x or -x.
func eyes(world box3d.WorldId, body box3d.Vec3, toX float64) view {
	return view{eye: box3d.Add(body, vec(0, .6, 0)), yaw: -90 * toX, tanX: 1, tanY: .6, world: world}
}

func TestStatueMovesOnlyUnseen(t *testing.T) {
	world, _ := statueHall(t)
	player, start := vec(-8, .3, 0), vec(-3, .3, 0)
	for name, c := range map[string]struct {
		change func(*view)
		moves  bool
	}{
		"looked at":        {func(*view) {}, false},
		"eyes closed":      {func(v *view) { v.closed = true }, true},
		"looked away":      {func(v *view) { v.yaw = 90 }, true},
		"at the edge":      {func(v *view) { v.yaw = -90 - 46 }, false}, // a shoulder is still in view
		"beyond the edge":  {func(v *view) { v.yaw = -90 - 49 }, true},
		"below the screen": {func(v *view) { v.pitch = 60 }, true},
	} {
		s := newStatue(world, start)
		v := eyes(world, player, 1)
		c.change(&v)
		s.tick(nil, v, player, 1./60)
		if moved := s.Pos.X < start.X-.1; moved != c.moves {
			t.Errorf("%s: moved %v, want %v", name, moved, c.moves)
		}
	}
	// A wall between them counts as unseen, wherever the player looks.
	s := newStatue(world, vec(3, .3, 2))
	s.tick(nil, eyes(world, vec(-3, .3, 2), 1), vec(-3, .3, 2), 1./60)
	if s.Watched || s.Sees {
		t.Error("they see each other through the wall")
	}
}

func TestStatueKills(t *testing.T) {
	world, _ := statueHall(t)
	player := vec(-8, .3, 0)
	for _, harmless := range []bool{false, true} {
		s := newStatue(world, vec(-3, .3, 0))
		s.Harmless = harmless
		v := eyes(world, player, -1)
		dead := 0
		for range 60 {
			if s.tick(nil, v, player, 1./60) {
				dead++
			}
		}
		if want := map[bool]int{false: 1, true: 0}[harmless]; dead != want {
			t.Errorf("harmless %v: killed %d times", harmless, dead)
		}
		if gap := box3d.Length(box3d.Sub(s.Pos, player)); gap > .66 || gap < .4 {
			t.Errorf("it stands %v m away", gap)
		}
	}
	s := newStatue(world, vec(-7.5, .3, 0))
	s.Loose = false
	if s.tick(nil, eyes(world, player, -1), player, 1); s.Pos != vec(-7.5, .3, 0) || s.killed {
		t.Error("it moved before the breach")
	}
}

func TestStatueOpensDoors(t *testing.T) {
	for _, locked := range []bool{false, true} {
		world, door := statueHall(t)
		if door.Locked = locked; locked {
			addBox(world, matrix.NewVec3(0, 0, 0), 0, [3]float32{.06, .6, .5})
		}
		s := newStatue(world, vec(4, .3, 2), door)
		last := vec(-8, .3, 0) // where it saw the player
		s.last = &last
		away := vec(-8, .3, 15) // the player is somewhere else by now
		opened, there := 0., false
		for i := range 240 {
			s.tick(nil, eyes(world, away, -1), away, 1./60)
			door.Update(sim.Ticks(1./60), 80)
			if door.Open && opened == 0 {
				opened = float64(i) / 60
			}
			there = there || box3d.Length(box3d.Sub(s.Pos, last)) < .3
			if s.Pos.X < 0 && door.Fraction() < 1 {
				t.Fatal("it went through a shut door")
			}
		}
		if locked && (door.Open || s.Pos.X < 0) {
			t.Error("it passed a locked door")
		}
		if !locked && (opened < 1 || opened > 1.6 || !there) {
			t.Errorf("door opened after %v s, it got there: %v", opened, there)
		}
	}
}

func TestStatueMovesUpUnseen(t *testing.T) {
	world, door := statueHall(t)
	door.Door = sim.NewDoor(true)
	player := vec(-9, .3, 0)
	v := eyes(world, player, 1)
	for r := 0.; r < 1; r += .1 {
		s := newStatue(world, vec(30, .3, 30), door)
		s.rand = func() float64 { return r }
		if !s.moveUp(v, player) {
			t.Fatal("no place found")
		}
		// (8, 0) lies in the line of sight through the door, the rooms at the
		// side of the player do not count either.
		if s.Pos.X < 0 || math.Abs(float64(s.Pos.Z)) < .5 {
			t.Errorf("it appears in view at %v", s.Pos)
		}
	}
	// Nobody can walk through a locked door, so it comes to the other side.
	door.Door, door.Locked = sim.NewDoor(false), true
	leaf, _ := statueHall(t)
	addBox(leaf, matrix.NewVec3(0, 0, 0), 0, [3]float32{.06, .6, .5})
	addBox(leaf, matrix.NewVec3(-6.6, 0, -.6), 0, [3]float32{.6, 1.5, .73}) // hides (-4, 2)
	cut := newStatue(leaf, vec(4, .3, 2), door)
	cut.Nearest, cut.FarAway = 0, 100
	corner := vec(-9.5, .3, -2.5)
	if cut.net.near(corner) < 0 {
		t.Fatal("the player stands nowhere")
	}
	for range 600 {
		cut.tick(nil, eyes(leaf, corner, -1), corner, 1./60)
	}
	if cut.Pos.X > 0 {
		t.Error("it stays behind the locked door")
	}
	s := newStatue(world, vec(30, .3, 30), door)
	if s.moveUp(v, player) {
		t.Errorf("it appears at %v, but no way leads there", s.Pos)
	}
}

func TestBreachLight(t *testing.T) {
	b := Breach{Delay: 1, Dark: 4, Flicker: 1}
	for time, want := range map[float32]struct {
		light float32
		loose bool
	}{0: {1, false}, .9: {1, false}, 2.1: {0, false}, 5.9: {0, false}, 7.1: {1, true}} {
		if light, loose := b.power(time); light != want.light || loose != want.loose {
			t.Errorf("after %v s the light is %v, loose %v", time, light, loose)
		}
	}
	low := float32(1)
	for time := float32(1); time < 2; time += .05 {
		light, _ := b.power(time)
		if light < 0 || light > 1 {
			t.Errorf("light %v", light)
		}
		low = min(low, light)
	}
	if low > .3 {
		t.Error("the light does not flicker")
	}
}

func TestDeadPlayerFalls(t *testing.T) {
	world := testRoom(t)
	p := newPlayerState(vec(0, .3, 0), 0, func() float64 { return 0 })
	p.Die(neckText)
	for range 90 {
		p.tick(world, 1./60, controls{forward: 1, lookRight: 5})
	}
	if p.Yaw != 0 || math.Abs(float64(p.Pos.Z)) > .001 {
		t.Error("the dead player walks")
	}
	if e := p.eye(); e.Y > .2 || e.Y < .05 {
		t.Errorf("the eyes are at %v", e.Y)
	}
}

// SCP-173 rarely manages to open a door, and gives up otherwise.
func TestStatueSeldomOpensDoors(t *testing.T) {
	for _, chance := range []float32{.3, .5} {
		world, door := statueHall(t)
		s := newStatue(world, vec(-4, .3, 2), door)
		s.DoorChance = chance // the statue of the tests always rolls .4
		last := vec(4, .3, 2)
		s.last = &last
		for range 60 * 4 {
			s.search(nil, vec(8, .3, 0), 1./60)
			if door.Open {
				break
			}
		}
		if door.Open != (chance > .4) {
			t.Errorf("chance %v: open %v", chance, door.Open)
		}
		if !door.Open && s.Pos.X > 0 {
			t.Errorf("walked through a shut door to %v", s.Pos)
		}
	}
}
