package gameplay

import (
	"math"
	"testing"

	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering/loaders/kaiju_mesh"
)

// walkClip has two feet, each half of the time on the ground. The steps are
// uneven: on the ground they first go fast, then slowly.
func walkClip() *figureClip {
	foot := func(node int, shift float64) kaiju_mesh.AnimationTrack {
		t := kaiju_mesh.AnimationTrack{NodeIndex: node, PathType: kaiju_mesh.AnimPathTranslation}
		for i := range 41 {
			phase := math.Mod(float64(i)/40+shift, 1)
			y, z := .0, .2-.4*math.Sqrt(phase*2)
			if phase > .5 {
				y, z = .1, -.2+.4*(phase-.5)*2
			}
			t.Keys = append(t.Keys, kaiju_mesh.AnimationKey{Time: float64(i) / 40, Bone: &kaiju_mesh.AnimBone{
				PathType: t.PathType, Data: [4]matrix.Float{0, matrix.Float(y), matrix.Float(z)}}})
		}
		return t
	}
	head := kaiju_mesh.AnimationTrack{NodeIndex: 9, PathType: kaiju_mesh.AnimPathTranslation,
		Keys: []kaiju_mesh.AnimationKey{{Time: 0, Bone: &kaiju_mesh.AnimBone{Data: [4]matrix.Float{0, 1, 0}}}}}
	return &figureClip{seconds: 1, tracks: []kaiju_mesh.AnimationTrack{head, foot(1, 0), foot(2, .5)}}
}

func TestGait(t *testing.T) {
	c := walkClip()
	c.gait = gait(c)
	total := c.gait[len(c.gait)-1]
	if math.Abs(total-.8*slip) > .06 {
		t.Fatalf("one round is %v m, want %v", total, .8*slip)
	}
	time := .3
	for range 1000 { // many small steps are as good as a large one
		time = c.after(time, total/1000)
	}
	if off := math.Abs(math.Remainder(time-.3, c.seconds)); off > .01 {
		t.Errorf("after one round at %v s, want .3", time)
	}
}

// However many frames there are, a figure walks as far and turns on its way.
func TestWalkingIsSmoothAtAnyFrameRate(t *testing.T) {
	for _, rate := range []float64{30, 60, 144, 500} {
		var place matrix.Transform
		place.Initialize(nil)
		s := &FigureState{place: &place, Clip: "Walk"}
		s.pace = 1
		was, still := s.Pos, 0
		for range int(2 * rate) {
			s.WalkTo(box3d.Vec3{X: 5}, 1, 1/rate)
			if s.Pos == was {
				still++
			}
			was = s.Pos
		}
		if still > 0 || math.Abs(float64(s.Pos.X)-2) > .05 || math.Abs(math.Remainder(s.Yaw+90, 360)) > 3 {
			t.Errorf("at %v frames per second at %v after 2 s, looking to %v, %d frames without a step", rate, s.Pos, s.Yaw, still)
		}
	}
}
