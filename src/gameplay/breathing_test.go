package gameplay

import (
	"math"
	"testing"
)

func TestBreath(t *testing.T) {
	for _, c := range []struct {
		stamina float64
		n       int
		clip    string
		gain    float64
	}{
		{100, 0, "", 0}, {50, 1, "", 0},
		{49, 0, "Breath1", .3}, {35, 2, "Breath3", .5},
		{4.9, 1, "Breath0", 1}, {-20, 2, "Breath0", 1},
	} {
		clip, gain := breath(c.stamina, c.n)
		if clip != c.clip || math.Abs(float64(gain)-c.gain) > 1e-6 {
			t.Errorf("stamina %v: %q with %v, want %q with %v", c.stamina, clip, gain, c.clip, c.gain)
		}
	}
}
