package sim

import "testing"

func TestSweep(t *testing.T) {
	var s Sweep
	low, high, rest := 0.0, 0.0, 0
	for range 2000 {
		a := s.Update(1, 45)
		low, high = min(low, a), max(high, a)
		if a == 45 {
			rest++
		}
	}
	if low != -45 || high != 45 {
		t.Errorf("turns from %v to %v", low, high)
	}
	if rest < 200 || rest > 300 { // about 27 of 234 steps per round
		t.Errorf("rests %d steps at one end", rest)
	}
	if a := s.Update(1, 0); a != 0 {
		t.Errorf("a fixed camera turns to %v", a)
	}
}
