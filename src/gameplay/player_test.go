package gameplay

import (
	"testing"

	"game/sim"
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
