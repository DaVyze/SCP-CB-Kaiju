package sim

import "testing"

func TestFan(t *testing.T) {
	f := Fan{On: true, Speed: 1}
	switches := 0
	step := func(seconds float64, on bool) {
		for range int(seconds * 60) {
			f.Update(1./60, func() (float64, bool) { switches++; return 20, on })
		}
	}
	step(19, false)
	if !f.On || f.Speed < .999 || f.Turns < 18.9 {
		t.Errorf("before the first switch: %+v", f)
	}
	step(3, false)
	if f.On || f.Speed <= 0 || f.Speed >= 1 {
		t.Errorf("runs down softly: %+v", f)
	}
	step(17, true)
	if f.Speed > .01 {
		t.Errorf("stands still: %+v", f)
	}
	step(15, true)
	if !f.On || f.Speed < .9 || switches != 3 {
		t.Errorf("runs again: %+v after %d switches", f, switches)
	}
}
