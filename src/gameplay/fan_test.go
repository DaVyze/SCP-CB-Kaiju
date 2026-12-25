package gameplay

import (
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

func TestFanTurnsAroundItsAxis(t *testing.T) {
	var rotor engine.Entity
	rotor.Transform = *placed(90, matrix.NewVec3(0, 0, 0), 0)
	axis, blade := matrix.NewVec3(1, 0, 0), matrix.NewVec3(0, 1, 0)
	f := Fan{Speed: 300, Axis: axis, rotor: &rotor}
	before, up := worldDirection(&rotor.Transform, axis), worldDirection(&rotor.Transform, blade)
	for i, want := range []matrix.Float{1, .5, -.5, -1, -.5, .5, 1} { // a sixth of a turn each
		f.motor.Turns = float64(i) * .2
		f.turn()
		if d := worldDirection(&rotor.Transform, axis).Dot(before); d < .999 {
			t.Errorf("step %d: the axis tilts, %v", i, d)
		}
		nearF(t, "blade", float32(worldDirection(&rotor.Transform, blade).Dot(up)), float32(want), .01)
	}
}
