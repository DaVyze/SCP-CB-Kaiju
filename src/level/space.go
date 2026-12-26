package level

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// space remembers which heights are taken above each square metre.
type space map[[2]int][][2]int

func (s space) add(boxes []Box) {
	for _, b := range boxes {
		for x := b[0]; x < b[3]; x++ {
			for z := b[2]; z < b[5]; z++ {
				s[[2]int{x, z}] = append(s[[2]int{x, z}], [2]int{b[1], b[4]})
			}
		}
	}
}

func (s space) blocked(boxes []Box) bool {
	for _, b := range boxes {
		for x := b[0]; x < b[3]; x++ {
			for z := b[2]; z < b[5]; z++ {
				for _, h := range s[[2]int{x, z}] {
					if b[1] < h[1] && b[4] > h[0] {
						return true
					}
				}
			}
		}
	}
	return false
}

func (space) meets(a, b []Box) bool {
	for _, p := range a {
		for _, q := range b {
			if p[0] < q[3] && p[3] > q[0] && p[1] < q[4] && p[4] > q[1] && p[2] < q[5] && p[5] > q[2] {
				return true
			}
		}
	}
	return false
}

// turnedBoxes gives the boxes of a room where it stands.
func turnedBoxes(boxes []Box, p Placement) []Box {
	out := make([]Box, len(boxes))
	for i, b := range boxes {
		for range p.Yaw / 90 % 4 { // east becomes south
			b = Box{b[2], b[1], -b[3], b[5], b[4], -b[0]}
		}
		x, z := p.X*Cell, p.Z*Cell
		out[i] = Box{b[0] + x, b[1], b[2] + z, b[3] + x, b[4], b[5] + z}
	}
	return out
}

// overhang measures how much of a room lies outside its cell.
func overhang(boxes []Box) (n int) {
	for _, b := range boxes {
		for x := b[0]; x < b[3]; x++ {
			for z := b[2]; z < b[5]; z++ {
				if x < -4 || x > 3 || z < -4 || z > 3 {
					n++
				}
			}
		}
	}
	return n
}

// Attach adds the space of a part that stands far off, like a surface that only
// a lift leads to. It stands at x, y, z and is turned by yaw, as
// seen from the unturned room.
func (t *Template) Attach(boxes []Box, x, y, z, yaw int) {
	for _, b := range turnedBoxes(boxes, Placement{Yaw: yaw}) {
		t.Boxes = append(slices.Clip(t.Boxes), Box{b[0] + x, b[1] + y, b[2] + z, b[3] + x, b[4] + y, b[5] + z})
	}
}

// ParseBoxes reads six numbers for each box, separated by spaces.
func ParseBoxes(text string) (out []Box, err error) {
	words := strings.Fields(text)
	if len(words)%6 != 0 {
		return nil, fmt.Errorf("%d numbers are no whole boxes", len(words))
	}
	for i, w := range words {
		if i%6 == 0 {
			out = append(out, Box{})
		}
		if out[i/6][i%6], err = strconv.Atoi(w); err != nil {
			return nil, err
		}
	}
	return out, nil
}
