package level

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"runtime"
	"sync"
	"testing"
)

// realRooms reads the rooms of the game from the files the stage is built from.
func realRooms(t testing.TB) (out []Template) {
	t.Helper()
	var plan struct {
		Rooms []struct {
			Name, Model, Shape, Attached string
			Sections                     []int
			Gate, Weight                 int
			Fixed, Once                  bool
			Pos                          [3]int
			Yaw                          int
		}
	}
	spaces := map[string][]Box{}
	for file, to := range map[string]any{"rooms": &plan, "spaces": &spaces} {
		data, err := os.ReadFile("../../tools/" + file + ".json")
		if err == nil {
			err = json.Unmarshal(data, to)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	index := map[string]int{}
	for _, r := range plan.Rooms {
		if r.Attached == "" {
			shape, err := ParseShape(r.Shape)
			if err != nil {
				t.Fatal(r.Name, err)
			}
			index[r.Name] = len(out)
			out = append(out, Template{Name: r.Name, Shape: shape, Sections: r.Sections, Gate: r.Gate, Weight: r.Weight, Fixed: r.Fixed, Once: r.Once, Boxes: spaces[r.Model]})
		}
	}
	// The surface of gate A: the way there from its room, seen unturned.
	out[index["Tor_A"]].Attach(spaces["gatea_opt"], 0, 40, -40, 0)
	return out
}

func check(p Plan, rooms []Template) error {
	at := map[[2]int]Placement{}
	used := map[int]int{}
	space := space{}
	for _, r := range p.Rooms {
		if _, taken := at[[2]int{r.X, r.Z}]; taken {
			return fmt.Errorf("two rooms at %d, %d", r.X, r.Z)
		}
		at[[2]int{r.X, r.Z}] = r
		if r.Copy != used[r.Template] {
			return fmt.Errorf("copy %d of %s comes after %d others", r.Copy, rooms[r.Template].Name, used[r.Template])
		}
		used[r.Template]++
		if boxes := turnedBoxes(rooms[r.Template].Boxes, r); space.blocked(boxes) {
			return fmt.Errorf("%s at %d, %d cuts into another room", rooms[r.Template].Name, r.X, r.Z)
		} else {
			space.add(boxes)
		}
	}
	for i, r := range rooms {
		if (r.Once || r.Fixed || r.Gate > 0) && used[i] != 1 {
			return fmt.Errorf("%s is there %d times", r.Name, used[i])
		}
	}
	doors := map[[2]int]int{}
	for _, d := range p.Doors {
		doors[[2]int{d.X2, d.Z2}]++
	}
	seen := map[[2]int]bool{}
	var visit func(r Placement)
	links := 0
	var bad error
	visit = func(r Placement) {
		here := [2]int{r.X, r.Z}
		if seen[here] {
			return
		}
		seen[here] = true
		exits := rooms[r.Template].Shape.exits(r.Yaw)
		for side, step := range steps {
			next, ok := at[[2]int{r.X + step[0], r.Z + step[1]}]
			if ok != exits[side] {
				bad = fmt.Errorf("%s at %v: side %d has exit %v and neighbour %v", rooms[r.Template].Name, here, side, exits[side], ok)
			}
			if !ok {
				continue
			}
			if !rooms[next.Template].Shape.exits(next.Yaw)[(side+2)%4] {
				bad = fmt.Errorf("%s at %v leads to a wall", rooms[r.Template].Name, here)
			}
			if doors[[2]int{2*r.X + step[0], 2*r.Z + step[1]}] != 1 {
				bad = fmt.Errorf("no single door beside %v", here)
			}
			links++
			visit(next)
		}
	}
	visit(p.Rooms[0])
	if bad != nil {
		return bad
	}
	if len(seen) != len(p.Rooms) || links != 2*len(p.Doors) {
		return fmt.Errorf("%d of %d rooms can be reached, %d links, %d doors", len(seen), len(p.Rooms), links, len(p.Doors))
	}
	// Each section has its rows, with the gate between them.
	for _, r := range p.Rooms {
		room := rooms[r.Template]
		ok := room.Fixed || room.Gate > 0 && r.Z == p.Gates[room.Gate-1]
		for _, s := range room.Sections {
			ok = ok || (s == 1 || r.Z > p.Gates[s-2]) && (s == 3 || r.Z < p.Gates[s-1])
		}
		if !ok {
			return fmt.Errorf("%s stands in the wrong section, row %d, gates %v", room.Name, r.Z, p.Gates)
		}
	}
	if n := len(p.Rooms); n < 80 || n > 130 {
		return fmt.Errorf("%d rooms", n)
	}
	return nil
}

func TestThousandSeeds(t *testing.T) {
	rooms := realRooms(t)
	var wait sync.WaitGroup
	seeds := make(chan Seed)
	var lock sync.Mutex
	failed, tries, worst := 0, 0, 0
	for range max(1, runtime.NumCPU()/2) {
		wait.Go(func() {
			for s := range seeds {
				p, err := Generate(s, rooms)
				if err == nil {
					err = check(p, rooms)
				}
				lock.Lock()
				tries += p.Tries
				worst = max(worst, p.Tries)
				if err != nil {
					if failed++; failed < 6 {
						t.Errorf("seed %v: %v", s, err)
					}
				}
				lock.Unlock()
			}
		})
	}
	for i := range Seed(1000) {
		seeds <- i * 0x9E3779B97F4A7C1 >> 4
	}
	seeds <- 1<<60 - 1
	close(seeds)
	wait.Wait()
	t.Logf("%.1f tries on average, %d at most, %d failed", float64(tries)/1001, worst, failed)
}

// Seeds are shared in bug reports. If this fails, old seeds give new maps: that
// is fine after a change to the rooms, but has to be on purpose.
func TestSameSeedSameMap(t *testing.T) {
	rooms := realRooms(t)
	hash := func(s Seed) uint32 {
		p, err := Generate(s, rooms)
		if err != nil {
			t.Fatal(err)
		}
		h := fnv.New32a()
		for _, r := range p.Rooms {
			fmt.Fprintln(h, rooms[r.Template].Name, r.Copy, r.X, r.Z, r.Yaw)
		}
		return h.Sum32()
	}
	if hash(1) != hash(1) || hash(1) == hash(2) {
		t.Error("the seed does not decide the map")
	}
	const known = 3585424798
	if got := hash(173); got != known {
		t.Errorf("seed 173 gives map %d, it was %d", got, known)
	}
}

func TestImpossibleRoomsAreAnError(t *testing.T) {
	rooms := realRooms(t)
	for i := range rooms {
		if rooms[i].Name == "SCP008" {
			rooms[i].Boxes = []Box{{-200, 0, -200, 200, 3, 200}}
		}
	}
	if _, err := Generate(1, rooms); err == nil {
		t.Error("a room as large as the map fits")
	}
}

func BenchmarkGenerate(b *testing.B) {
	rooms := realRooms(b)
	for i := range b.N {
		Generate(Seed(i), rooms)
	}
}
