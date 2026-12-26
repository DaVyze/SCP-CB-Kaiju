package gameplay

import (
	"math"
	"testing"

	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering/loaders/kaiju_mesh"
)

func TestTurnTo(t *testing.T) {
	for _, c := range []struct{ from, to, step, want float64 }{
		{0, 90, 30, 30}, {0, 20, 30, 20}, {170, -170, 5, 175}, {-170, 170, 5, -175}, {350, 10, 30, 370},
	} {
		if got := turnTo(c.from, c.to, c.step); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("turnTo(%v, %v, %v) = %v, want %v", c.from, c.to, c.step, got, c.want)
		}
	}
}

// A figure looks along the same angle as a player.
func TestYawToMatchesThePlayer(t *testing.T) {
	for _, to := range []box3d.Vec3{{Z: -1}, {X: 1}, {X: -2, Z: 3}} {
		yaw, _ := yawTo(box3d.Vec3{}, to)
		look := (&PlayerState{Yaw: yaw}).forward()
		if dot := box3d.Dot(look, to) / box3d.Length(to); dot < .999 {
			t.Errorf("yaw %v does not look to %v but %v", yaw, to, look)
		}
	}
}

func testClip() *figureClip {
	key := func(x matrix.Float) *kaiju_mesh.AnimBone {
		return &kaiju_mesh.AnimBone{PathType: kaiju_mesh.AnimPathTranslation, Data: [4]matrix.Float{x}}
	}
	return &figureClip{seconds: 2, tracks: []kaiju_mesh.AnimationTrack{{NodeIndex: 3, PathType: kaiju_mesh.AnimPathTranslation,
		Keys: []kaiju_mesh.AnimationKey{{Time: 0, Bone: key(0)}, {Time: 2, Bone: key(4)}}}}}
}

func TestClipRepeatsOrHolds(t *testing.T) {
	x := func(p map[int]jointPose) matrix.Float { return p[3][kaiju_mesh.AnimPathTranslation][0] }
	c := testClip()
	if got := x(c.pose(3, false)); math.Abs(float64(got-2)) > 1e-5 {
		t.Errorf("a repeated clip is at %v, want 2", got)
	}
	if got := x(c.pose(3, true)); got != 4 {
		t.Errorf("a held clip is at %v, want 4", got)
	}
	if got := x(blendPoses(c.pose(0, true), c.pose(2, true), .25)); math.Abs(float64(got-1)) > 1e-5 {
		t.Errorf("blended to %v, want 1", got)
	}
}
