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

func TestCreditsSection(t *testing.T) {
	names := []string{"Port", "Engine", "Programmers"}
	for _, c := range []struct {
		below []float32 // how far each heading ends below the top edge
		want  string
	}{
		{[]float32{30, 100, 170}, ""}, // the first heading is still visible itself
		{[]float32{0, 70, 140}, "Port"},
		{[]float32{-60, 10, 80}, "Port"},
		{[]float32{-71, -1, 69}, "Engine"},
		{[]float32{-900, -800, -700}, "Programmers"},
	} {
		if got := creditsSection(names, c.below); got != c.want {
			t.Errorf("%v: %q, want %q", c.below, got, c.want)
		}
	}
}
