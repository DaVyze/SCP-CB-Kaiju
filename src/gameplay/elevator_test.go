package gameplay

import (
	"testing"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
)

func TestElevatorCarriesThePlayer(t *testing.T) {
	p := &PlayerState{Pos: box3d.Vec3{X: 1, Y: .3, Z: 1}}
	upper, lower := &DoorState{Door: sim.NewDoor(true)}, &DoorState{Door: sim.NewDoor(false)}
	e := Elevator{CabinSize: 2.2, doors: [2]*DoorState{upper, lower}, player: func() *PlayerState { return p },
		cabins: [2]matrix.Vec3{matrix.NewVec3(1.5, 0, 1), matrix.NewVec3(20, -22, 5)}}
	if m := e.press(1); m != "" || !e.lift.Moving || upper.Open {
		t.Fatalf("a call from the other floor: %q, %+v", m, e.lift)
	}
	if m := e.press(0); m != elevatorBusyText {
		t.Errorf("pressed on the way: %q", m)
	}
	e.lift = sim.Elevator{}
	upper.Open = true
	e.press(0)
	from := e.lift.At
	if !e.lift.Update(10, 5, true) {
		t.Fatal("did not arrive")
	}
	e.arrive(from)
	nearF(t, "x", p.Pos.X, 19.5, .001)
	nearF(t, "y", p.Pos.Y, -21.7, .001)
	nearF(t, "z", p.Pos.Z, 5, .001)
	if !lower.Open || upper.Open {
		t.Error("the wrong door is open")
	}
	p.Pos.X = 25 // left the cabin
	if m := e.press(1); m != elevatorHereText || e.lift.Moving {
		t.Errorf("called from outside although it is there: %q", m)
	}
}
