package gameplay

import "testing"

func TestCreditsRollWaitsFirst(t *testing.T) {
	r := creditsRoll{wait: 10, speed: 40}
	if d := r.advance(9.5); d != 0 {
		t.Errorf("rolled %v during the delay", d)
	}
	if d := r.advance(1); d != 20 {
		t.Errorf("only the time after the delay counts: %v, want 20", d)
	}
	if d := r.advance(0.5); d != 20 {
		t.Errorf("rolling: %v, want 20", d)
	}
}

func TestCreditsHeadingIsRolledOver(t *testing.T) {
	const height = 30
	for _, c := range []struct {
		below   []float32 // how far each heading starts below the top edge
		current int
		visible float32
	}{
		{[]float32{0, 100, 200}, 0, 30},  // at the top from the start
		{[]float32{5, 105, 205}, -1, 0},  // still on its way
		{[]float32{-70, 30, 130}, 0, 30}, // the next one touches it
		{[]float32{-80, 20, 120}, 0, 20}, // and rolls over it
		{[]float32{-100, 0, 100}, 1, 30}, // until it has taken the place
		{[]float32{-900, -800, -700}, 2, 30},
	} {
		if current, visible := pinnedHeading(c.below, height); current != c.current || visible != c.visible {
			t.Errorf("%v: %d with %v px, want %d with %v px", c.below, current, visible, c.current, c.visible)
		}
	}
}
