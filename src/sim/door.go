package sim

import "math"

const (
	DoorTravel = 0.716 // metres each leaf slides
	DoorTicks  = 90    // duration of the movement
)

// Door is a sliding door. Its leaves start and stop softly, following the sine
// in UpdateDoors of the original.
type Door struct {
	Open bool // where it is or moves to

	phase float64 // 0 closed, 1 open
}

func NewDoor(open bool) *Door {
	d := &Door{Open: open}
	if open {
		d.phase = 1
	}
	return d
}

// Update moves the leaves. duration is the whole way in ticks.
func (d *Door) Update(ticks, duration float64) {
	step := 1.0
	if duration > 0 {
		step = ticks / duration
	}
	if !d.Open {
		step = -step
	}
	d.phase = min(max(d.phase+step, 0), 1)
	if math.Abs(d.phase-math.Round(d.phase)) < 1e-9 {
		d.phase = math.Round(d.phase)
	}
}

// Fraction is how far the leaves have slid, 0 is closed and 1 open.
func (d *Door) Fraction() float64 { return (1 - math.Cos(d.phase*math.Pi)) / 2 }

func (d *Door) Moving() bool { return d.Open && d.phase < 1 || !d.Open && d.phase > 0 }
