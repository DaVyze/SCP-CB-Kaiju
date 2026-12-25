package gameplay

import (
	"testing"

	"kaijuengine.com/rendering/lighting"
)

func TestSneakEdge(t *testing.T) {
	sharpen, _ := lighting.NewCameraPass(sharpenPass, "sharpen")
	edge, _ := lighting.NewCameraPass(sneakPass, lighting.CameraGraph)
	stack := lighting.CameraStack{sharpen, edge}
	for _, c := range []struct {
		strength float32
		changed  bool
	}{{0, true}, {0, false}, {.4, true}, {.4, false}, {1, true}, {0, true}} {
		before := stack[0]
		if got := setSneakEdge(&stack, c.strength); got != c.changed {
			t.Errorf("%v: changed %v, want %v", c.strength, got, c.changed)
		}
		if stack[1].Disabled != (c.strength == 0) || c.strength > 0 && float32(stack[1].Values[0]) != c.strength {
			t.Errorf("%v: %+v", c.strength, stack[1])
		}
		if stack[0] != before {
			t.Error("the other passes must stay")
		}
	}
	if none := (lighting.CameraStack{sharpen}); setSneakEdge(&none, 1) {
		t.Error("a stage without the effect has nothing to change")
	}
}
