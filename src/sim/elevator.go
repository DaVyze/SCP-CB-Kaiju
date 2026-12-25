package sim

// Elevator rides between two floors. It waits with an open door on the floor
// where it stands, like UpdateElevators of the original.
type Elevator struct {
	At     int // 0 or 1, the floor where it stands or that it leaves
	Moving bool

	ridden float64
}

// Call sends it to the other floor. It reports false while it is on its way.
func (e *Elevator) Call() bool {
	if e.Moving {
		return false
	}
	e.Moving, e.ridden = true, 0
	return true
}

// Update moves it on while the doors are shut. duration is the ride in ticks.
// It reports the moment of the arrival, then At is the new floor.
func (e *Elevator) Update(ticks, duration float64, shut bool) (arrived bool) {
	if !e.Moving || !shut {
		return false
	}
	if e.ridden += ticks; e.ridden < duration {
		return false
	}
	e.Moving, e.At = false, 1-e.At
	return true
}
