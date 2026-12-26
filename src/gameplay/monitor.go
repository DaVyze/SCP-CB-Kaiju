package gameplay

import (
	"log/slog"
	"math/rand/v2"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

// Monitor brings the picture of a screen to life: Each one runs a little
// differently, and all go dark while the power is out. Noise, bar and glitches
// are controls of the material (room_screen_… in Material Studio).
//
//kaiju:component game.Monitor
type Monitor struct {
	Phase float32 `default:"0" tip:"Shifts the noise and the blinking, 0 to 1. Monitors with the same value run alike, 0 picks one at random."`
	Mains bool    `default:"true" tip:"Goes dark during a power cut."`

	screens []screen
	ready   bool
	power   float32
}

// screen is a drawn surface with a material that has the control "emissive".
type screen struct {
	data interface {
		SetFloat(id string, value matrix.Float) error
	}
	glow matrix.Float
}

func (m *Monitor) Update(ctx engine.Context, _ matrix.Float) {
	if !m.ready { // surfaces are not there yet when components start
		m.ready, m.power = true, 1
		phase := m.Phase
		if phase == 0 {
			phase = rand.Float32()
		}
		m.collect(ctx.Entity, matrix.Float(phase))
	}
	power := float32(1)
	if m.Mains {
		power = LampPower(ctx.Host)
	}
	m.dim(power)
}

// dim gives the screens a part of their full glow.
func (m *Monitor) dim(power float32) {
	if power == m.power {
		return
	}
	m.power = power
	for _, s := range m.screens {
		if err := s.data.SetFloat("emissive", s.glow*matrix.Float(power)); err != nil {
			slog.Warn("cannot dim a monitor", "error", err)
		}
	}
}

func (m *Monitor) collect(e *engine.Entity, phase matrix.Float) {
	for _, data := range e.NamedData("ShaderData") {
		d, ok := data.(*rendering.PropertyDrawInstance)
		if !ok {
			continue
		}
		if glow, ok := d.Property("emissive"); ok {
			if value, ok := glow.(matrix.Float); ok {
				m.screens = append(m.screens, screen{d, value})
			}
		}
		if err := d.SetFloat("phase", phase); err != nil {
			slog.Warn("the material of this monitor is not animated", "monitor", e.Name(), "error", err)
		}
	}
	for _, child := range e.Children {
		m.collect(child, phase)
	}
}
