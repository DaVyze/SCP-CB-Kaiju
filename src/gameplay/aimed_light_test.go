package gameplay

import (
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

// Kaiju shines along the negative Up of the light, which ignores the parents.
func TestLightFollowsItsHousing(t *testing.T) {
	for _, yaw := range []matrix.Float{0, 90, 135, 180, -60} {
		var room, head, light engine.Entity
		for _, e := range []*engine.Entity{&room, &head, &light} {
			e.Init(nil)
		}
		head.SetParent(&room)
		light.SetParent(&head)
		room.Transform.SetRotation(matrix.NewVec3(0, yaw, 0))
		head.Transform.SetRotation(matrix.NewVec3(55, 0, 0))
		want := worldDirection(&head.Transform, matrix.NewVec3(0, 1, 0))
		aim(&light)
		if d := light.Transform.Up().Dot(want); d < .999 {
			t.Errorf("yaw %v: shines along %v, want %v", yaw, light.Transform.Up().Negative(), want.Negative())
		}
	}
}
