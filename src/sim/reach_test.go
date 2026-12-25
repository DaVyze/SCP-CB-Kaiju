package sim

import (
	"slices"
	"testing"
)

func TestReach(t *testing.T) {
	// 0 - 1 - 2 in a row, 3 behind a closed door, 0 - 2 also by a narrow gap.
	links := []Link{{0, 1, 1}, {2, 1, .5}, {0, 2, .25}, {2, 3, 0}}
	for start, want := range [][]float64{{1, 1, .5, 0}, {1, 1, .5, 0}, {.5, .5, 1, 0}, {0, 0, 0, 1}} {
		if got := Reach(4, start, links); !slices.Equal(got, want) {
			t.Errorf("from %d: %v, want %v", start, got, want)
		}
	}
}
