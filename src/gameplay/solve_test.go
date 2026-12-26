package gameplay

import (
	"math"
	"os"
	"slices"
	"testing"

	"game/level"
	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
)

// roomWays tells what a player with a key card gets to in a room, coming in
// from each exit.
type roomWays struct {
	exits []box3d.Vec3
	leads [][]bool
	cards []int  // best card within reach of each exit
	fine  []bool // SCP-914 is within reach
}

// Each random map can be won: the player finds the cards for all doors on the
// way to a gate, and never needs one from behind its own door.
func TestCardsSolveMaps(t *testing.T) {
	dir := os.Getenv("SCPCB_DIR")
	if dir == "" {
		t.Skip("SCPCB_DIR not set")
	}
	plan := readPlan(t)
	ways := map[string]*[6]roomWays{}
	for _, r := range plan.Rooms {
		ways[r.Name] = &[6]roomWays{}
	}
	t.Run("rooms", func(t *testing.T) {
		for _, r := range plan.Rooms {
			levels := []int{0} // the ways only change where a door needs the card
			for _, d := range plan.Doors {
				if d.Room == r.Name && d.Card > 0 && !d.Open {
					levels = append(levels, d.Card)
				}
			}
			t.Run(r.Name, func(t *testing.T) {
				t.Parallel()
				for card := range 6 {
					wanted := false
					for _, l := range levels {
						wanted = wanted || l == card
					}
					if wanted {
						ways[r.Name][card] = waysThrough(t, dir, plan, r, card, card == slices.Max(levels))
					} else {
						ways[r.Name][card] = ways[r.Name][card-1]
					}
				}
			})
		}
	})
	stage := mainStage(t)
	a, err := newArranger(&stage)
	if err != nil {
		t.Fatal(err)
	}
	for seed := range 300 {
		m, err := level.Generate(level.Seed(seed), a.templates)
		if err != nil {
			t.Fatal(err)
		}
		if card, won := solve(m, a.templates, ways); !won {
			t.Errorf("seed %d: stuck with card %d", seed, card)
		}
	}
}

// waysThrough walks a room with a key card. With all each item must be in reach.
func waysThrough(t *testing.T, dir string, plan floorPlan, r planRoom, card int, all bool) (w roomWays) {
	world, exits, lifts := roomWorld(t, dir, plan, r, card)
	w.exits = exits
	plain := len(r.Items) == 0 // TestExitsConnected has walked the simple rooms
	for _, d := range plan.Doors {
		plain = plain && (d.Room != r.Name || d.Card == 0)
	}
	if plain {
		open := slices.Repeat([]bool{true}, len(exits))
		return roomWays{exits, slices.Repeat([][]bool{open}, len(exits)), make([]int, len(exits)), make([]bool, len(exits))}
	}
	for n, from := range exits {
		if k := slices.IndexFunc(w.leads, func(l []bool) bool { return l[n] }); k >= 0 { // the same way back
			w.leads, w.cards, w.fine = append(w.leads, w.leads[k]), append(w.cards, w.cards[k]), append(w.fine, w.fine[k])
			continue
		}
		places, _ := reach(world, lifts, from)
		at := func(p box3d.Vec3, within float32) bool {
			for _, q := range places {
				if box3d.Length(box3d.Sub(p, q)) < within {
					return true
				}
			}
			return false
		}
		var leads []bool
		for _, to := range exits {
			leads = append(leads, at(to, .5))
		}
		best := 0
		for _, i := range r.Items {
			n := cardLevel(i.Kind)
			if n <= best && !all {
				continue
			}
			lies, ok := ground(world, vec(i.Pos[0], i.Pos[1], i.Pos[2]))
			if !ok {
				t.Errorf("%s at %v falls out of the room", i.Kind, i.Pos)
			}
			found := slices.ContainsFunc(places, func(p box3d.Vec3) bool {
				return canReach(world, box3d.Add(p, vec(0, .6, 0)), box3d.Add(lies, vec(0, .03, 0)), itemReach)
			})
			if found {
				best = max(best, n)
			} else if all {
				t.Errorf("nobody can reach %s at %v, it lies at %v", i.Kind, i.Pos, lies)
			}
		}
		w.leads, w.cards = append(w.leads, leads), append(w.cards, best)
		w.fine = append(w.fine, r.Name == "SCP914" && at(vec(0, .3, -.9), .6))
	}
	return w
}

// solve walks a map from the start room with better and better cards.
func solve(m level.Plan, rooms []level.Template, ways map[string]*[6]roomWays) (card int, won bool) {
	cells := map[[2]int]level.Placement{}
	for _, p := range m.Rooms {
		cells[[2]int{p.X, p.Z}] = p
	}
	for {
		best := card
		type entry struct {
			cell [2]int
			exit int
		}
		seen := map[entry]bool{{[2]int{0, 0}, 0}: true}
		queue := []entry{{[2]int{0, 0}, 0}}
		for len(queue) > 0 {
			e := queue[0]
			queue = queue[1:]
			p := cells[e.cell]
			name := rooms[p.Template].Name
			w := ways[name][card]
			if (name == "Tor_A" || name == "Ausgang") && card == 5 {
				return card, true
			}
			best = max(best, w.cards[e.exit])
			if w.fine[e.exit] && card > 0 && card < 3 { // better ones may fail
				best = max(best, card+1)
			}
			for n, ok := range w.leads[e.exit] {
				if !ok {
					continue
				}
				out := turned(matrix.NewVec3(matrix.Float(w.exits[n].X), 0, matrix.Float(w.exits[n].Z)), float64(p.Yaw))
				next := [2]int{p.X + int(math.Round(float64(out.X())/4)), p.Z + int(math.Round(float64(out.Z())/4))}
				q, ok := cells[next]
				if !ok {
					continue
				}
				for k, in := range ways[rooms[q.Template].Name][card].exits {
					back := turned(matrix.NewVec3(matrix.Float(in.X), 0, matrix.Float(in.Z)), float64(q.Yaw))
					if math.Abs(float64(back.X()+out.X()))+math.Abs(float64(back.Z()+out.Z())) < 1 {
						if f := (entry{next, k}); !seen[f] {
							seen[f] = true
							queue = append(queue, f)
						}
					}
				}
			}
		}
		if best == card {
			return card, false
		}
		card = best
	}
}
