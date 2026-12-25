package gameplay

import (
	"testing"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
)

func TestLoopCorridor(t *testing.T) {
	at := placed(90, matrix.NewVec3(0, 0, 0), 0) // X leads to -Z
	origin := at.WorldPosition()
	l := LoopCorridor{Length: 4, Size: matrix.NewVec3(12, 3, 2)}
	var all []*DoorState
	for _, x := range []matrix.Float{-5.03, -2.97, -1.03, 1.03, 2.97, 5.03} {
		all = append(all, &DoorState{Door: sim.NewDoor(false), Pos: origin.Add(matrix.NewVec3(0, 0, -x))})
	}
	exit := &DoorState{Door: sim.NewDoor(false), Pos: origin.Add(matrix.NewVec3(4, 0, 0))}
	l.group(at, append(all, exit))
	if len(l.doors) != 2 || len(l.doors[0]) != 3 || len(l.doors[1]) != 3 {
		t.Fatalf("groups: %v", l.doors)
	}
	all[3].Open = true
	l.follow()
	for i, want := range []bool{false, true, false, true, false, true} {
		if all[i].Open != want {
			t.Errorf("door %d: open %v", i, all[i].Open)
		}
	}
	all[1].Open = false
	l.follow()
	if all[3].Open || all[5].Open || exit.Open {
		t.Error("the doors do not shut together")
	}
	p := &PlayerState{Pos: box3d.Vec3{X: 10.4, Y: .3, Z: 20 - 2.1}}
	l.wrap(at, p)
	nearF(t, "x", p.Pos.X, 10.4, .001)
	nearF(t, "z", p.Pos.Z, 20+1.9, .001)
	l.wrap(at, p)
	nearF(t, "stays", p.Pos.Z, 20+1.9, .001)
	p.Pos.X = 13
	p.Pos.Z = 17
	l.wrap(at, p)
	nearF(t, "outside", p.Pos.Z, 17, .001)
}
