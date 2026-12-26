package gameplay

import (
	"testing"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
)

func TestButtonReach(t *testing.T) {
	w := testRoom(t) // walls at x=2 and z=-2
	button := vec(0, 1, -1.95)
	for name, c := range map[string]struct {
		eye  box3d.Vec3
		want bool
	}{
		"in front":     {vec(0, .9, -1.4), true},
		"to the side":  {vec(.4, .9, -1.5), true},
		"too far":      {vec(0, .9, -1.2), false},
		"another room": {vec(0, .9, 5), false},
	} {
		if got := canReach(w, c.eye, button, .7); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestButtonBehindWall(t *testing.T) {
	w := testRoom(t)
	if canReach(w, vec(0, 1, -1.7), vec(0, 1, -2.2), .7) {
		t.Error("reached through the wall")
	}
}

// placed gives a child at pos that is turned by yaw inside a turned parent.
func placed(parentYaw matrix.Float, pos matrix.Vec3, yaw matrix.Float) *matrix.Transform {
	var parent, child matrix.Transform
	parent.Initialize(nil)
	child.Initialize(nil)
	parent.SetPosition(matrix.NewVec3(10, 0, 20))
	parent.SetRotation(matrix.NewVec3(0, parentYaw, 0))
	child.SetParent(&parent)
	child.SetLocalPosition(pos)
	child.SetRotation(matrix.NewVec3(0, yaw, 0))
	return &child
}

func TestLeavesSlideAlongTheWall(t *testing.T) {
	for _, c := range []struct {
		door, leaf matrix.Float
		x, z       float32 // where one metre leads
	}{{0, 0, 1, 0}, {0, 180, -1, 0}, {90, 0, 0, -1}, {90, 180, 0, 1}, {180, 0, -1, 0}, {180, 180, 1, 0}} {
		leaf := placed(c.door, matrix.NewVec3(0, 0, 0), c.leaf)
		l := newLeaf(leaf, 1)
		l.place(1)
		p := leaf.WorldPosition()
		nearF(t, "x", float32(p.X()), 10+c.x, .001)
		nearF(t, "z", float32(p.Z()), 20+c.z, .001)
		l.place(0)
		nearF(t, "closed", float32(leaf.WorldPosition().Z()), 20, .001)
	}
}

func TestButtonStuckInWall(t *testing.T) {
	w, eye := testRoom(t), vec(0, 1, -1.5)
	var button matrix.Transform
	button.Initialize(nil)
	button.SetPosition(matrix.NewVec3(0, 1, -2.03))
	if canReach(w, eye, vec(0, 1, -2.03), .7) {
		t.Error("the wall should hide the origin")
	}
	if !canReach(w, eye, buttonFront(&button), .7) {
		t.Error("the front is not reachable")
	}
	f := buttonFront(placed(180, matrix.NewVec3(0, 0, 0), 0))
	nearF(t, "turned front", f.Z, 20-.055, .001)
}

func TestHandMarksButton(t *testing.T) {
	eye := vec(0, 1, 0)
	at := func(yaw, pitch float64, button box3d.Vec3) (x, y float32) {
		return handOffset(eye, yaw, pitch, button)
	}
	x, y := at(0, 0, vec(0, 1, -1))
	nearF(t, "straight x", x, 0, .001)
	nearF(t, "straight y", y, 0, .001)
	if x, _ := at(0, 0, vec(.5, 1, -1)); x <= 0 {
		t.Errorf("button on the right drawn at %v", x)
	}
	if _, y := at(0, 0, vec(0, .5, -1)); y <= 0 {
		t.Errorf("lower button drawn at %v", y)
	}
	x, _ = at(0, 0, vec(.1, 1, 1)) // behind, stays at the edge
	nearF(t, "behind", x, 1./3, .001)
	x, _ = at(350, 0, vec(0, 1, -1)) // turned right by 10 degrees
	if x >= 0 {
		t.Errorf("button on the left drawn at %v", x)
	}
}

func TestDoorwayPush(t *testing.T) {
	const half = doorHalfDepth + bodyRadius
	for name, c := range map[string]struct {
		x, y, z float64
		want    float64 // new z, only the direction and the end matter
	}{
		"front": {0, .3, .05, half}, "back": {0, .3, -.05, -half},
		"middle": {0, .3, 0, half}, "clear": {0, .3, .4, .4},
		"beside": {.9, .3, .05, .05}, "upstairs": {0, 1.8, .05, .05},
	} {
		z := c.z
		for range 100 {
			z += doorwayPush(c.x, c.y, z, doorHalfWidth, doorHalfDepth, 1)
		}
		if z < c.want-.005 || z > c.want+.005 {
			t.Errorf("%s: ends at %v, want %v", name, z, c.want)
		}
	}
}

// The tunnels have unseen walls 10 cm in front of the edge of the buttons.
func TestButtonBehindUnseenEdge(t *testing.T) {
	w := testRoom(t) // walls at x=2 and z=-2
	var button matrix.Transform
	button.Initialize(nil)
	button.SetPosition(matrix.NewVec3(2.1, 1, -1.8))
	if !canPress(w, vec(1.85, 1.1, -1.4), &button, .7) {
		t.Error("the edge hides the button")
	}
	if canPress(w, vec(1.85, 1.1, -1.95), &button, .7) {
		t.Error("reached from behind")
	}
	button.SetPosition(matrix.NewVec3(2.4, 1, -1.8))
	if canPress(w, vec(1.85, 1.1, -1.4), &button, .7) {
		t.Error("reached far through the wall")
	}
}

// Two doors in a corner: the one in view counts, even if the other is closer.
func TestLookPicksButton(t *testing.T) {
	w, eye := testRoom(t), vec(1.55, 1, -1.5) // walls at x=2 and z=-2
	door := func(x, z, yaw matrix.Float) *DoorState {
		var button matrix.Transform
		button.Initialize(nil)
		button.SetPosition(matrix.NewVec3(x, 1, z))
		button.SetRotation(matrix.NewVec3(0, yaw, 0))
		return &DoorState{Door: sim.NewDoor(false), Buttons: []*matrix.Transform{&button}}
	}
	ahead, right := door(1.5, -2, 0), door(2, -1.5, -90) // the right one is closer
	for name, c := range map[string]struct {
		yaw, pitch float64
		doors      []*DoorState
		want       *DoorState
	}{
		"ahead":            {0, 0, []*DoorState{ahead, right}, ahead},
		"right":            {-90, 0, []*DoorState{ahead, right}, right},
		"other order":      {0, 0, []*DoorState{right, ahead}, ahead},
		"mostly ahead":     {-30, -20, []*DoorState{ahead, right}, ahead},
		"mostly right":     {-60, -20, []*DoorState{ahead, right}, right},
		"only one, behind": {180, 0, []*DoorState{ahead}, ahead},
	} {
		var s InteractionState
		look := PlayerState{Yaw: c.yaw, Pitch: c.pitch}
		if s.find(w, c.doors, nil, eye, look.forward(), .7); s.Target != c.want {
			t.Errorf("%s: wrong button, any: %v", name, s.Target != nil)
		}
	}
}
