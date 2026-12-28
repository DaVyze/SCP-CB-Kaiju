package roomconv

import (
	"math"
	"slices"
	"strings"
)

// The original hangs dark lamps next to small lights in the ceiling. Here the
// lamps give the light: each one becomes a prop with a bulb of its own, and the
// ceiling lights beside them disappear.
const (
	lampFile    = "lamp2.x"
	lampLow     = 0.0015 // the shade reaches this far below the origin of the model
	lampReach   = 2      // a lamp replaces ceiling lights up to this far away
	cableFactor = 3      // the original cable of 5 mm is hardly visible
)

func isLampTexture(name string) bool { return strings.Contains(strings.ToLower(name), "office_lamps") }

// split groups triangles that touch each other. Vertices at the same place count
// as one, because models repeat them for every texture edge.
func split(pos [][3]float32, tris [][3]int32) [][][3]int32 {
	parent := make([]int, len(pos))
	first := map[[3]int32]int{}
	for i, p := range pos {
		var key [3]int32
		for k := range 3 {
			key[k] = int32(math.Round(float64(p[k]) * 1e4))
		}
		if _, ok := first[key]; !ok {
			first[key] = i
		}
		parent[i] = first[key]
	}
	root := func(i int) int {
		for parent[i] != i {
			i = parent[i]
		}
		return i
	}
	for _, t := range tris {
		a := root(int(t[0]))
		parent[root(int(t[1]))] = a
		parent[root(int(t[2]))] = root(a)
	}
	index := map[int]int{}
	var parts [][][3]int32
	for _, t := range tris {
		r := root(int(t[0]))
		n, ok := index[r]
		if !ok {
			n = len(parts)
			index[r] = n
			parts = append(parts, nil)
		}
		parts[n] = append(parts[n], t)
	}
	return parts
}

func corners(pos [][3]float32, tris [][3]int32) (lo, hi [3]float32) {
	var pts [][3]float32
	for _, t := range tris {
		pts = append(pts, pos[t[0]], pos[t[1]], pos[t[2]])
	}
	return bounds(pts)
}

// lampsIn finds the lamps that are part of a room.
func lampsIn(pos [][3]float32, tris [][3]int32) (lamps []ModelData) {
	for _, part := range split(pos, tris) {
		lo, hi := corners(pos, part)
		at := [3]float32{(lo[0] + hi[0]) / 2, lo[1] + lampLow, (lo[2] + hi[2]) / 2}
		// Only shades count, not bulbs or cables. room2C has two lamps in one place.
		twin := slices.ContainsFunc(lamps, func(l ModelData) bool {
			return math.Hypot(float64(l.Pos[0]-at[0]), float64(l.Pos[2]-at[2])) < .1
		})
		if hi[0]-lo[0] > .2 && !twin {
			lamps = append(lamps, ModelData{File: lampFile, Scale: [3]float32{1, 1, 1}, Pos: at})
		}
	}
	return lamps
}

// withoutCeilingLights drops the flat lights that hang next to a lamp.
func withoutCeilingLights(pos [][3]float32, tris [][3]int32, lamps []ModelData) (left [][3]int32) {
	for _, part := range split(pos, tris) {
		lo, hi := corners(pos, part)
		replaced, row, nearest := false, 0, math.Inf(1)
		for _, l := range lamps {
			dx, dz := (lo[0]+hi[0])/2-l.Pos[0], (lo[2]+hi[2])/2-l.Pos[2]
			if l.File != lampFile || hi[1]-lo[1] >= .02 || lo[1] <= l.Pos[1] {
				continue
			}
			if math.Hypot(float64(dx), float64(dz)) < lampReach {
				replaced = true
				break
			}
			// A continuous row of pendant lamps already lights the corridor
			// between cells. Never extend the search across the cell walls.
			if math.Abs(float64(dz)) < .05 && lo[1]-l.Pos[1] < .25 {
				row++
				nearest = min(nearest, math.Abs(float64(dx)))
			}
		}
		if !replaced && !(row >= 3 && nearest < 2.6) {
			left = append(left, part...)
		}
	}
	return left
}

// lampPart names a piece of the lamp by its shape and thickens the cable.
func lampPart(pos [][3]float32, tris [][3]int32) string {
	lo, hi := corners(pos, tris)
	switch width := hi[0] - lo[0]; {
	case width > .2:
		return ""
	case width > .02:
		return "lampbulb"
	}
	seen := map[int32]bool{}
	for _, t := range tris {
		for _, i := range t {
			if !seen[i] {
				seen[i] = true
				for _, k := range []int{0, 2} {
					middle := (lo[k] + hi[k]) / 2
					pos[i][k] = middle + (pos[i][k]-middle)*cableFactor
				}
			}
		}
	}
	return "lampcable"
}
