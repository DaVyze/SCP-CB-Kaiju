package gameplay

import "testing"

func TestStepClip(t *testing.T) {
	for _, c := range []struct {
		metal, run bool
		n          int
		want       string
	}{
		{false, false, 0, "Step1"}, {false, true, 2, "Run3"},
		{true, false, 4, "StepMetal5"}, {true, true, 7, "RunMetal8"},
	} {
		if got := StepClip(c.metal, c.run, c.n); got != c.want {
			t.Errorf("StepClip(%v, %v, %d) = %q, want %q", c.metal, c.run, c.n, got, c.want)
		}
	}
}

func TestStepGain(t *testing.T) {
	if stepGain(0) != 1 {
		t.Error("standing steps are not at full volume")
	}
	nearF(t, "crouched", stepGain(1), .4, 1e-6)
}
