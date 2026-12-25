package gameplay

import (
	"slices"
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

// drawing is the smallest thing Kaiju can draw.
type drawing struct{ rendering.ShaderDataBase }

func (*drawing) Size() int { return 0 }

func drawn(e *engine.Entity) *drawing {
	d := &drawing{}
	d.Setup()
	e.StoreShaderData(d)
	return d
}

func TestRoomsBehindDoorsAreNotDrawn(t *testing.T) {
	var room, prop, other engine.Entity
	for _, e := range []*engine.Entity{&room, &prop, &other} {
		e.Init(nil)
	}
	prop.SetParent(&room)
	wall, chair, far := drawn(&room), drawn(&prop), drawn(&other)
	parts := []roomPart{{root: &room, zones: []int{0, 1}}, {root: &other, zones: []int{2}}}
	check := func(reach []float64, nearSeen, farSeen bool) {
		t.Helper()
		showRooms(parts, reach)
		for d, want := range map[*drawing]bool{wall: nearSeen, chair: nearSeen, far: farSeen} {
			if d.IsInView() != want {
				t.Errorf("reach %v: drawn %v, want %v", reach, d.IsInView(), want)
			}
		}
	}
	check([]float64{0, 1, 0}, true, false) // one zone of the room is enough
	check([]float64{0, 0, .01}, false, true)
	check([]float64{0, 0, 0}, false, false)
	check(nil, true, true) // outside of all zones
	if !room.IsActive() || !prop.IsActive() {
		t.Error("the rooms must keep their sounds and collision")
	}
}

// A door is drawn from both sides, also while it still starts to move.
func TestDoorZones(t *testing.T) {
	zones := []zoneBox{
		{0, matrix.NewVec3(0, 0, 0), matrix.NewVec3(4, 3, 4)},
		{1, matrix.NewVec3(4, 0, 0), matrix.NewVec3(8, 3, 4)},
	}
	east := matrix.NewVec3(1, 0, 0)
	for x, want := range map[matrix.Float][]int{4: {1, 0}, 2: {0, 0}, 8: {1}, 20: {}} {
		got := doorZones(zones, matrix.NewVec3(x, 0, 2), east)
		if len(got) != len(want) {
			t.Fatalf("door at %v: zones %v, want %v", x, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("door at %v: zones %v, want %v", x, got, want)
			}
		}
	}
	if doorGap(0, true, .3) <= 0 || doorGap(0, false, .3) != 0 || doorGap(.6, true, .3) != 1 {
		t.Error("gap of the door is wrong")
	}
}

// Through a window one can see a door of the same room that leads out of
// another zone. Without it there would be a hole in the wall.
func TestDoorsBelongToTheWholeRoom(t *testing.T) {
	rooms := []roomPart{{zones: []int{0, 1}}, {zones: []int{2}}, {zones: []int{3}}}
	got := wholeRooms(rooms, []int{1, 2})
	slices.Sort(got)
	if !slices.Equal(got, []int{0, 1, 2}) {
		t.Errorf("zones %v", got)
	}
	if got = wholeRooms(rooms, []int{4}); !slices.Equal(got, []int{4}) {
		t.Errorf("zone without a room: %v", got)
	}
}
