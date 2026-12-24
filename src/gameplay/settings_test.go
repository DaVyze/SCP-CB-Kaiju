package gameplay

import (
	"kaijuengine.com/rendering"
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

func TestRayTracingOption(t *testing.T) {
	if s := raySettings(false); s != (rendering.RayTracingSettings{}) {
		t.Errorf("switched off: %+v", s)
	}
	// Eight of the nine lamps in the room, so shadows do not jump nearby.
	if s := raySettings(true); !s.LocalShadows || !s.AmbientOcclusion || s.MaxLights != 8 || s.Reflections {
		t.Errorf("switched on: %+v", s)
	}
}
