package sim

import "math"

const (
	walkSpeed    = 0.018
	sprintFactor = 2.5
	gravity      = 0.006
	maxDrop      = -2
)

type Input struct {
	Forward, Right   float64 // -1 to 1
	Sprint, Crouched bool
}

func (in Input) Moving() bool { return in.Forward != 0 || in.Right != 0 }

// Motion is the walking state. Crouch runs from 0 (standing) to 1.
type Motion struct{ Speed, Crouch, Drop, Shake float64 }

// Update returns the wanted movement for this frame and whether a foot hits
// the ground. Yaw is in degrees, 0 looks along -Z and positive turns left.
func (m *Motion) Update(ticks float64, in Input, yaw float64, sprinting, onGround bool) (delta [3]float64, step bool) {
	crouch := 0.0
	if in.Crouched {
		crouch = 1
	}
	m.Crouch = Curve(crouch, m.Crouch, 10, ticks)
	factor := 1.0
	if sprinting {
		factor = sprintFactor
	}
	if in.Moving() {
		m.Speed = Curve(walkSpeed*factor/(1+m.Crouch), m.Speed, 20, ticks)
		before := math.Mod(m.Shake, 360)
		m.Shake = math.Mod(m.Shake+ticks*min(factor, 1.5)*7, 720)
		step = before < 180 && math.Mod(m.Shake, 360) >= 180
		sin, cos := math.Sincos(yaw * math.Pi / 180)
		length := math.Hypot(in.Forward, in.Right)
		f, r := in.Forward/length, in.Right/length
		delta[0] = (r*cos - f*sin) * m.Speed * ticks
		delta[2] = (-r*sin - f*cos) * m.Speed * ticks
	} else {
		m.Speed = max(Curve(0, m.Speed-0.1, 1, ticks), 0)
	}
	if onGround {
		m.Drop = 0
	} else {
		m.Drop = max(m.Drop-gravity*ticks, maxDrop)
	}
	delta[1] = m.Drop * ticks
	return delta, step
}

// EyeOffset is the camera height above the body centre, with head bob.
func (m *Motion) EyeOffset() float64 {
	return 0.6 - 0.3*m.Crouch + sinDeg(m.Shake)/(20+20*m.Crouch)*0.6
}
