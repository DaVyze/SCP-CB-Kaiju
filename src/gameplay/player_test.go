package gameplay

import (
	"math/rand/v2"
	"testing"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine/cameras"
	"kaijuengine.com/matrix"
)

func newState() *PlayerState {
	return newPlayerState(vec(0, .3, 1.5), 0, func() float64 { return 0 })
}

func TestPlayerWalksAndStops(t *testing.T) {
	w, s := testRoom(t), newState()
	for range 70 {
		s.tick(w, 1.0/70, controls{forward: 1})
	}
	if s.Pos.Z > 1 {
		t.Errorf("did not walk forward: %v", s.Pos)
	}
	z := s.Pos.Z
	s.tick(w, 1.0/70, controls{})
	s.tick(w, 1.0/70, controls{})
	nearF(t, "z after stop", s.Pos.Z, z, .001)
	nearF(t, "eye", s.eye().Y, .9, .06)
}

func TestPlayerLookLimits(t *testing.T) {
	w, s := testRoom(t), newState()
	s.tick(w, 1.0/70, controls{lookRight: 90, lookUp: 500, pitchLimit: 70})
	if s.Pitch != 70 || s.Yaw != -90 {
		t.Errorf("pitch %v yaw %v", s.Pitch, s.Yaw)
	}
	f := s.forward()
	if f.X <= 0 || f.Y <= 0 {
		t.Errorf("mouse right and up looks to %v", f)
	}
}

func TestPlayerCrouchToggles(t *testing.T) {
	w, s := testRoom(t), newState()
	s.tick(w, 1.0/70, controls{crouch: true})
	for range 200 {
		s.tick(w, 1.0/70, controls{})
	}
	nearF(t, "crouch", float32(s.Motion.Crouch), 1, .01)
	s.tick(w, 1.0/70, controls{crouch: true})
	for range 200 {
		s.tick(w, 1.0/70, controls{})
	}
	nearF(t, "crouch", float32(s.Motion.Crouch), 0, .01)
}

func TestPlayerCountsSteps(t *testing.T) {
	w, s := testRoom(t), newState()
	for range 150 {
		s.tick(w, 1.0/sim.TicksPerSecond, controls{right: .5})
	}
	if s.Steps < 2 || s.Steps > 4 {
		t.Errorf("%d steps", s.Steps)
	}
}

func TestPlayerSurvivesHitch(t *testing.T) {
	w, s := testRoom(t), newState()
	s.Pos.Y = 2
	for range 40 {
		s.tick(w, 3, controls{})
	}
	nearF(t, "y", s.Pos.Y, .3, .03)
}

// Behind the edge of the test room there is nothing. The player comes back to
// a place some steps before it and does not keep falling.
func TestPlayerFallsOutOfTheMap(t *testing.T) {
	world, s := testRoom(t), newState()
	s.Pos = vec(-1, .3, 0)
	west := controls{forward: 1, pitchLimit: 70}
	s.Yaw = 90
	fell, rescued := false, false
	for range 60 * 20 {
		s.tick(world, 1./60, west)
		fell = fell || s.Pos.Y < -2
		if fell && s.Pos.Y > 0 {
			rescued = true
			break
		}
	}
	if !fell || !rescued {
		t.Fatalf("fell %v, rescued %v, at %v", fell, rescued, s.Pos)
	}
	for range 60 {
		s.tick(world, 1./60, controls{pitchLimit: 70})
	}
	if s.Pos.Y < .2 || !s.onGround {
		t.Errorf("after the rescue at %v, on the ground: %v", s.Pos, s.onGround)
	}
}

// A lift moves the player far down in one step, that is no fall.
func TestCarriedPlayerIsNotRescued(t *testing.T) {
	world, s := testRoom(t), newState()
	s.Pos = vec(0, 60, 0)
	s.safe = [2]box3d.Vec3{s.Pos, s.Pos}
	s.carry(matrix.NewVec3(0, -59, 0))
	for range 70 {
		s.tick(world, 1./60, controls{pitchLimit: 70})
	}
	if s.Pos.Y > 1 || !s.onGround {
		t.Errorf("at %v, on the ground: %v", s.Pos, s.onGround)
	}
}

// The camera of the host stays when a new game starts, so the fall of a dead
// player must not tilt the view of the next one.
func TestNewGameLooksUpright(t *testing.T) {
	camera := cameras.NewStandardCamera(16, 9, 16, 9, matrix.Vec3Zero())
	dead := newPlayerState(box3d.Vec3{}, 90, rand.Float64)
	dead.Die(neckText)
	dead.deadFor = fallTime
	dead.aim(camera)
	if up := camera.Up().Y(); up > .5 {
		t.Fatalf("the dead player still looks upright: %v", up)
	}
	newPlayerState(box3d.Vec3{}, 90, rand.Float64).aim(camera)
	if up := camera.Up().Y(); up < .999 {
		t.Errorf("the next player looks tilted: %v", up)
	}
}
