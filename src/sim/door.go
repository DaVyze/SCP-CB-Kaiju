package sim

import "math"

const (
	DoorTravel = 0.716 // metres each leaf slides
	DoorTicks  = 90    // duration of the movement
	doorWarn   = 110   // siren before a door shuts by itself
)

// Door is a sliding door. Its leaves start and stop softly, following the sine
// in UpdateDoors of the original.
type Door struct {
	Open bool    // where it is or moves to
	Hold float64 // ticks it stays open before it shuts by itself, 0 for ever

	phase  float64 // 0 closed, 1 open
	waited float64 // ticks since it is fully open
}

func NewDoor(open bool) *Door {
	d := &Door{Open: open}
	if open {
		d.phase = 1
	}
	return d
}

// Update moves the leaves. duration is the whole way in ticks. It reports the
// moment to sound the siren of a door that is about to shut.
func (d *Door) Update(ticks, duration float64) (warn bool) {
	if d.Open && d.phase == 1 && d.Hold > 0 {
		before := d.Hold - d.waited
		d.waited += ticks
		left := d.Hold - d.waited
		if left <= 0 {
			d.Open, d.waited = false, 0
		}
		return before > doorWarn && left <= doorWarn
	}
	d.waited = 0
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
	return false
}

// Fraction is how far the leaves have slid, 0 is closed and 1 open.
func (d *Door) Fraction() float64 { return (1 - math.Cos(d.phase*math.Pi)) / 2 }

func (d *Door) Moving() bool { return d.Open && d.phase < 1 || !d.Open && d.phase > 0 }
