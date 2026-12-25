package sim

// Sweep turns from side to side and rests at both ends, like the security
// cameras of the original.
type Sweep struct {
	at   float64
	back bool
}

const sweepRest = 1.3 // it turns this much further than it shows

// Update turns it by step degrees and returns the angle, at most limit to each side.
func (s *Sweep) Update(step, limit float64) float64 {
	if limit <= 0 {
		return 0
	}
	if s.back {
		step = -step
	}
	s.at += step
	if end := limit * sweepRest; s.at > end {
		s.at, s.back = end, true
	} else if s.at < -end {
		s.at, s.back = -end, false
	}
	return min(max(s.at, -limit), limit)
}
