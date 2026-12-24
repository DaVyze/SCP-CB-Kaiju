package gameplay

import "testing"

func TestFrameRateAveragesOverInterval(t *testing.T) {
	var r frameRate
	updates := 0
	r.sample(1000, 20) // turned on late, earlier frames must not count
	for i := 1; i <= 120; i++ {
		if r.sample(1000+uint64(i), 20+float64(i)/120) {
			updates++
		}
	}
	nearF(t, "fps", float32(r.fps), 120, .5)
	if updates != 2 {
		t.Errorf("%d updates in one second, want 2", updates)
	}
}
