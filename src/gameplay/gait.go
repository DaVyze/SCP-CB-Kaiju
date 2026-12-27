package gameplay

import (
	"cmp"
	"math"
	"slices"

	"kaijuengine.com/rendering/loaders/kaiju_mesh"
)

// slip lets the feet slide this much, so that small steps look less hasty.
const slip = 1.1

// gait measures how far a walk goes: in each moment as far as the foot on the
// ground moves back. The recorded steps are uneven, so a walk at one speed would
// slide. The clip has to look along Z.
func gait(c *figureClip) []float64 {
	const parts = 48
	at := func(n int, node int) (y, z float64) {
		p := c.pose(c.seconds*float64(n%parts)/parts, false)[node][kaiju_mesh.AnimPathTranslation]
		return float64(p[1]), float64(p[2])
	}
	// The two feet are the lowest joints.
	type foot struct {
		node int
		y    float64
	}
	var feet []foot
	for _, t := range c.tracks {
		if t.PathType == kaiju_mesh.AnimPathTranslation {
			sum := 0.
			for n := range parts {
				y, _ := at(n, t.NodeIndex)
				sum += y
			}
			feet = append(feet, foot{t.NodeIndex, sum / parts})
		}
	}
	if len(feet) < 2 {
		return nil
	}
	slices.SortFunc(feet, func(a, b foot) int { return cmp.Compare(a.y, b.y) })
	way := make([]float64, parts)
	for n := range way {
		for _, f := range feet[:2] {
			_, from := at(n, f.node)
			_, to := at(n+1, f.node)
			way[n] = max(way[n], from-to)
		}
	}
	// Even out the change from foot to foot, or the legs would twitch.
	for range 2 {
		was := slices.Clone(way)
		for n := range way {
			way[n] = 0
			for k := -3; k <= 3; k++ {
				way[n] += was[(n+k+parts)%parts] / 7
			}
		}
	}
	out := make([]float64, parts+1)
	for n, w := range way {
		out[n+1] = out[n] + max(w, 1e-4)*slip
	}
	return out
}

// after gives the time in a walk some metres later.
func (c *figureClip) after(time, metres float64) float64 {
	parts := float64(len(c.gait) - 1)
	total := c.gait[len(c.gait)-1]
	place := math.Mod(time, c.seconds) / c.seconds * parts
	n := min(int(place), len(c.gait)-2)
	want := math.Mod(c.gait[n]+(c.gait[n+1]-c.gait[n])*(place-float64(n))+metres, total)
	n, _ = slices.BinarySearch(c.gait, want)
	n = max(n, 1)
	return (float64(n-1) + (want-c.gait[n-1])/(c.gait[n]-c.gait[n-1])) / parts * c.seconds
}
