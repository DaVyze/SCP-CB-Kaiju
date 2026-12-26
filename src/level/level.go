package level

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

// Shape is the kind of a room by its exits. Without a turn an End opens to the
// north (+z), a Straight north and south, a Corner north and east, a Tee
// everywhere but south.
type Shape int

const (
	End Shape = iota
	Straight
	Corner
	Tee
	Cross
)

var shapeNames = []string{"end", "straight", "corner", "tee", "cross"}

func ParseShape(name string) (Shape, error) {
	if n := slices.Index(shapeNames, name); n >= 0 {
		return Shape(n), nil
	}
	return 0, fmt.Errorf("unknown room shape %q", name)
}

// steps leads to the neighbours in the north, east, south and west.
var steps = [4][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}

// exits tells for each side whether a room turned by yaw is open there.
func (s Shape) exits(yaw int) (out [4]bool) {
	open := [][4]bool{{true}, {true, false, true}, {true, true}, {true, true, false, true}, {true, true, true, true}}[s]
	for side, o := range open {
		out[(side+yaw/90)%4] = o
	}
	return out
}

// Box is space a room takes up, in metres around its middle: the least x, y and
// z, then the greatest.
type Box [6]int

// Template is a room that can be used in a map.
type Template struct {
	Name     string
	Shape    Shape
	Sections []int // 1 to 3
	Gate     int   // stands between this section and the next one
	Weight   int   // how often an ordinary room comes up
	Once     bool  // a special room, exactly once in each map
	Fixed    bool  // part of the start, the first is the end where the player begins
	Boxes    []Box
}

// Placement puts a copy of a template on the grid. Cells are Cell metres wide.
type Placement struct{ Template, Copy, X, Z, Yaw int }

// Cell is the distance between two rooms in metres.
const Cell = 8

// Border is a door between two rooms, in half cells.
type Border struct {
	X2, Z2, Yaw int
	Open        bool // at the start
	Tunnels     bool // leads to a room of the second section
}

type Plan struct {
	Rooms []Placement
	Doors []Border
	Gates [2]int // rows of the gates
	Tries int
}

const (
	left, right = -7, 7 // columns of the map
	maxTries    = 200
)

var ErrNoMap = errors.New("no map found for this seed")

// Generate lays out a map. The same seed and templates always give the same map.
func Generate(seed Seed, rooms []Template) (Plan, error) {
	g := generator{Rand: rand.New(rand.NewPCG(uint64(seed), 173)), rooms: rooms}
	for try := 1; try <= maxTries; try++ {
		g.layout()
		if g.enough() && g.fill() {
			return Plan{g.placed, g.doors(), g.gates, try}, nil
		}
	}
	return Plan{Tries: maxTries}, ErrNoMap
}

type cell [2]int

type generator struct {
	*rand.Rand
	rooms  []Template
	taken  map[cell]bool
	cells  []cell // taken ones in the order they came
	gates  [2]int
	placed []Placement
	space  space
	used   []int
}

// between gives a random number, both limits included.
func (g *generator) between(low, high int) int { return low + g.IntN(high-low+1) }

func (g *generator) take(x, z int) {
	if c := (cell{x, z}); !g.taken[c] {
		g.taken[c] = true
		g.cells = append(g.cells, c)
	}
}

// layout draws halls from west to east and corridors that join them, like the
// original game. Touching cells are always joined.
func (g *generator) layout() {
	g.taken, g.cells = map[cell]bool{}, nil
	g.take(0, 0)
	g.take(0, 1)
	x, z := 0, 2
	for section := 1; section <= 3; section++ {
		first := z
		from, to := g.hall(x, x, z)
		height := g.between(3, 4)
		low, high := g.corridors(from, to, z, height, true)
		z += height
		from, to = g.hall(low, high, z)
		if section < 3 {
			g.gates[section-1] = z + g.between(2, 3)
			height = g.gates[section-1] - z + 1
			x, _ = g.corridors(from, to, z, height, false)
			z += height
		} else {
			g.corridors(from, to, z, 3, false)
			z += 3
		}
		g.deadEnds(section, first, z-2)
	}
}

// hall fills a row that reaches at least from low to high.
func (g *generator) hall(low, high, z int) (from, to int) {
	length := max(g.between(9, 13), high-low+1)
	from = g.between(max(left, high-length+1), min(low, right-length+1))
	to = from + length - 1
	for x := from; x <= to; x++ {
		g.take(x, z)
	}
	return from, to
}

// corridors lead north from a hall. The first one goes all the way up, to give
// the way on. It returns the columns that do so. With loops there can be more.
func (g *generator) corridors(from, to, z, height int, loops bool) (low, high int) {
	x := from
	if g.IntN(2) == 0 {
		x = to
	}
	low, high = x, x
	for n := range g.between(4, 5) {
		length := height - 1
		if n > 0 {
			if x = g.between(from, to); g.taken[cell{x, z + 1}] || g.taken[cell{x - 1, z + 1}] || g.taken[cell{x + 1, z + 1}] {
				continue
			}
			if !loops || g.IntN(3) > 0 {
				length = g.between(1, height-2)
			} else {
				low, high = min(low, x), max(high, x)
			}
		}
		for i := 1; i <= length; i++ {
			g.take(x, z+i)
		}
	}
	return low, high
}

func (g *generator) shape(c cell) (Shape, int) {
	open, n := [4]bool{}, 0
	for side, s := range steps {
		if g.taken[cell{c[0] + s[0], c[1] + s[1]}] {
			open[side] = true
			n++
		}
	}
	for s := End; s <= Cross; s++ {
		for yaw := 0; yaw < 360; yaw += 90 {
			if s.exits(yaw) == open {
				return s, yaw
			}
		}
	}
	return End, -1 // a cell on its own
}

// deadEnds adds rooms beside corridors until the special ends have a choice.
func (g *generator) deadEnds(section, first, last int) {
	missing := g.need(section, End) + 2
	crosses := g.need(section, Cross)
	for _, c := range g.cells {
		if s, _ := g.shape(c); c[1] >= first && c[1] <= last && s == End {
			missing--
		} else if s == Cross && c[1] >= first {
			crosses--
		}
	}
	for try := range 300 {
		if missing <= 0 && crosses <= 0 {
			return
		}
		c := cell{g.between(left, right), g.between(first, last)}
		if g.taken[c] {
			continue
		}
		beside, n := cell{}, 0
		for _, s := range steps {
			if next := (cell{c[0] + s[0], c[1] + s[1]}); g.taken[next] {
				beside, n = next, n+1
			}
		}
		if s, _ := g.shape(beside); n == 1 && (s == Tee || s == Straight && (crosses <= 0 || try > 200)) && beside[1] >= first {
			g.take(c[0], c[1])
			missing--
			if s == Tee {
				crosses--
			}
		}
	}
}

// need counts the special rooms of a shape.
func (g *generator) need(section int, s Shape) (n int) {
	for _, r := range g.rooms {
		if r.Once && r.Shape == s && r.Sections[0] == section {
			n++
		}
	}
	return n
}

func (g *generator) section(c cell) int {
	switch {
	case c[1] < 2 || c[1] == g.gates[0] || c[1] == g.gates[1]:
		return 0 // start and gates
	case c[1] < g.gates[0]:
		return 1
	case c[1] < g.gates[1]:
		return 2
	}
	return 3
}

// enough tells whether every special room can have a cell of its shape.
func (g *generator) enough() bool {
	var have [4][5]int
	for _, c := range g.cells {
		s, _ := g.shape(c)
		have[g.section(c)][s]++
	}
	for section := 1; section <= 3; section++ {
		for s := End; s <= Cross; s++ {
			if have[section][s] < g.need(section, s) {
				return false
			}
		}
	}
	return true
}

// fill gives each cell a room, the largest special ones first.
func (g *generator) fill() bool {
	g.placed, g.space, g.used = nil, space{}, make([]int, len(g.rooms))
	open := map[cell]bool{}
	for _, c := range g.cells {
		open[c] = true
	}
	put := func(room int, c cell, turned bool, check bool) bool {
		s, yaw := g.shape(c)
		if turned && s == Straight {
			yaw += 180
		}
		p := Placement{room, g.used[room], c[0], c[1], yaw}
		boxes := turnedBoxes(g.rooms[room].Boxes, p)
		if g.space.blocked(boxes) {
			return false
		}
		if check {
			for _, other := range g.cells {
				if other != c && open[other] && g.space.meets(boxes, g.way(other)) {
					return false
				}
			}
		}
		g.space.add(boxes)
		g.placed = append(g.placed, p)
		g.used[room]++
		delete(open, c)
		return true
	}
	start := 0
	var special []int
	for i, r := range g.rooms {
		switch {
		case r.Fixed:
			if !put(i, cell{0, start}, false, true) {
				return false
			}
			start++
		case r.Gate > 0:
			for _, c := range g.cells {
				if c[1] == g.gates[r.Gate-1] && !put(i, c, false, true) {
					return false
				}
			}
		case r.Once:
			special = append(special, i)
		}
	}
	slices.SortStableFunc(special, func(a, b int) int { return overhang(g.rooms[b].Boxes) - overhang(g.rooms[a].Boxes) })
	for _, i := range special {
		if !g.somewhere(i, open, put) {
			return false
		}
	}
	for _, c := range g.cells {
		if open[c] && !g.ordinary(c, put) {
			return false
		}
	}
	return true
}

func (g *generator) somewhere(room int, open map[cell]bool, put func(int, cell, bool, bool) bool) bool {
	r := g.rooms[room]
	var fit []cell
	for _, c := range g.cells {
		if s, _ := g.shape(c); open[c] && s == r.Shape && slices.Contains(r.Sections, g.section(c)) {
			fit = append(fit, c)
		}
	}
	for _, n := range g.Perm(len(fit)) {
		turn := g.IntN(2) == 0
		if put(room, fit[n], turn, true) || r.Shape == Straight && put(room, fit[n], !turn, true) {
			return true
		}
	}
	return false
}

// ordinary picks a room by its weight. Rooms seen before come up less often.
func (g *generator) ordinary(c cell, put func(int, cell, bool, bool) bool) bool {
	shape, _ := g.shape(c)
	var fit []int
	var weights []int
	for i, r := range g.rooms {
		if r.Weight > 0 && r.Shape == shape && slices.Contains(r.Sections, g.section(c)) {
			fit = append(fit, i)
			weights = append(weights, max(1, r.Weight*10/(1+2*g.used[i])))
		}
	}
	for len(fit) > 0 {
		sum := 0
		for _, w := range weights {
			sum += w
		}
		n, pick := 0, g.IntN(sum)
		for pick >= weights[n] {
			pick -= weights[n]
			n++
		}
		turn := g.IntN(2) == 0
		if put(fit[n], c, turn, false) || shape == Straight && put(fit[n], c, !turn, false) {
			return true
		}
		fit, weights = slices.Delete(fit, n, n+1), slices.Delete(weights, n, n+1)
	}
	return false
}

// way is the space that any room in a cell needs at least.
func (g *generator) way(c cell) []Box {
	x, z := c[0]*Cell, c[1]*Cell
	out := []Box{{x - 1, 0, z - 1, x + 1, 2, z + 1}}
	for _, s := range steps {
		if g.taken[cell{c[0] + s[0], c[1] + s[1]}] {
			a, b := x+4*s[0], z+4*s[1]
			out = append(out, Box{min(x, a) - s[1]*s[1], 0, min(z, b) - s[0]*s[0], max(x, a) + s[1]*s[1], 2, max(z, b) + s[0]*s[0]})
		}
	}
	return out
}

func (g *generator) doors() (out []Border) {
	for _, c := range g.cells {
		for _, side := range []int{0, 1} {
			if s := steps[side]; g.taken[cell{c[0] + s[0], c[1] + s[1]}] {
				out = append(out, Border{2*c[0] + s[0], 2*c[1] + s[1], side * 90, c[1] > 1 && g.IntN(5) == 0,
					c[1] >= g.gates[0] && c[1] < g.gates[1]})
			}
		}
	}
	return out
}
