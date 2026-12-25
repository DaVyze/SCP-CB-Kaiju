package sim

import "math"

// Link joins two zones. Open is 0 for a closed door and 1 for an open one.
type Link struct {
	A, B int
	Open float64
}

// Reach tells for each of n zones how open the best way from the start is. The
// narrowest door on the way counts.
func Reach(n, start int, links []Link) []float64 {
	reach := make([]float64, n)
	reach[start] = 1
	for changed := true; changed; {
		changed = false
		for _, l := range links {
			for _, way := range [][2]int{{l.A, l.B}, {l.B, l.A}} {
				if through := math.Min(reach[way[0]], l.Open); through > reach[way[1]] {
					reach[way[1]], changed = through, true
				}
			}
		}
	}
	return reach
}
