package gameplay

import (
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/lighting"
	"math"
	"slices"
	"testing"

	"kaijuengine.com/rendering/gpu_types"
)

func TestPresentModes(t *testing.T) {
	fifo, mail, now := gpu_types.PresentModeFifo, gpu_types.PresentModeMailbox, gpu_types.PresentModeImmediate
	type modes = []gpu_types.PresentMode
	for _, c := range []struct {
		supported modes
		vsync     bool
		want      modes
	}{
		{modes{mail, fifo, now}, true, modes{fifo}},
		{modes{mail, fifo, now}, false, modes{now}},
		{modes{fifo, mail}, false, modes{mail}},
		{modes{fifo}, false, modes{fifo}},
	} {
		if got := presentModes(c.supported, c.vsync); !slices.Equal(got, c.want) {
			t.Errorf("presentModes(%v, %v) = %v, want %v", c.supported, c.vsync, got, c.want)
		}
	}
}

func TestRayTracingLevels(t *testing.T) {
	if s := raySettings(0); s != (rendering.RayTracingSettings{}) {
		t.Errorf("switched off: %+v", s)
	}
	for level, want := range map[int][2]int{1: {4, 1}, 2: {8, 1}, 3: {8, 2}} {
		s := raySettings(level)
		// With few rays per pixel larger lamps draw stripes into soft shadows.
		if s.LocalRadius <= 0 || s.LocalRadius > .01 {
			t.Errorf("level %d: lamps have a radius of %v m", level, s.LocalRadius)
		}
		if got := [2]int{s.MaxLights, s.Samples}; got != want || !s.LocalShadows || !s.AmbientOcclusion || s.Reflections {
			t.Errorf("level %d: %+v", level, s)
		}
	}
	for level, want := range []string{"Aus", "Niedrig", "Medium", "Hoch"} {
		if got := rayText(level); got != want {
			t.Errorf("level %d is called %q, want %q", level, got, want)
		}
	}
}

func TestRenderScale(t *testing.T) {
	for level, want := range []float32{0, .5, .77, 1} {
		if got := renderScale(level, true, true); got != want {
			t.Errorf("level %d: %v, want %v", level, got, want)
		}
		if got := renderScale(level, false, true); got != 0 {
			t.Errorf("level %d without ray tracing hardware: %v", level, got)
		}
		if got := renderScale(level, true, false); got != 0 {
			t.Errorf("level %d with the upscaler switched off: %v", level, got)
		}
	}
}

func TestSharpenOnlyWithUpscaler(t *testing.T) {
	grain, _ := lighting.NewCameraPass("grain", "filmGrain")
	sharpen, _ := lighting.NewCameraPass(sharpenPass, "sharpen")
	stack := lighting.CameraStack{grain, sharpen}
	enableSharpen(&stack, false)
	if stack[0].Disabled || !stack[1].Disabled {
		t.Errorf("without the upscaler only the sharpening should stop: %+v", stack[:2])
	}
	enableSharpen(&stack, true)
	if stack[1].Disabled {
		t.Error("the upscaler needs the sharpening")
	}
}

// Sliders for factors have 100 % in the middle and reach as far down as up.
func TestFactorSlider(t *testing.T) {
	for _, c := range []struct{ slider, factor float32 }{{0, .25}, {.25, .5}, {.5, 1}, {.75, 2}, {1, 4}} {
		if got := sliderFactor(c.slider, 4); math.Abs(float64(got-c.factor)) > 1e-5 {
			t.Errorf("slider %v gives %v, want %v", c.slider, got, c.factor)
		}
		if got := factorSlider(c.factor, 4); math.Abs(float64(got-c.slider)) > 1e-5 {
			t.Errorf("factor %v puts the slider at %v, want %v", c.factor, got, c.slider)
		}
	}
	if got := sliderFactor(.51, 4); got != 1 {
		t.Errorf("the middle should be easy to hit, got %v", got)
	}
}
