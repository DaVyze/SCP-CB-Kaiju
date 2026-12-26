package gameplay

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"game/level"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/matrix"
)

func mainStage(t testing.TB) stages.Stage {
	t.Helper()
	data, err := os.ReadFile("../../Content/Main.stage")
	if err != nil {
		t.Fatal(err)
	}
	var j stages.StageJson
	if err := json.Unmarshal(data, &j); err != nil {
		t.Fatal(err)
	}
	var s stages.Stage
	s.FromMinimized(j)
	return s
}

func newTransform(e *stages.EntityDescription, parent *matrix.Transform) *matrix.Transform {
	t := &matrix.Transform{}
	t.SetupRawTransform()
	if parent != nil {
		t.SetParent(parent)
	}
	t.SetPosition(e.Position)
	t.SetRotation(e.Rotation)
	t.SetScale(e.Scale)
	return t
}

func near(a, b matrix.Vec3) bool { return a.Subtract(b).Length() < .01 }

func TestArrangedStage(t *testing.T) {
	fixed := mainStage(t)
	const seed = 173
	s := mainStage(t)
	if err := ArrangeStage(&s, seed); err != nil {
		t.Fatal(err)
	}
	a, err := newArranger(&fixed)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := level.Generate(seed, a.templates)
	if err != nil {
		t.Fatal(err)
	}

	// Every ID is there once, and every reference leads to an object.
	ids := map[string]bool{}
	var each func(list []stages.EntityDescription, do func(*stages.EntityDescription))
	each = func(list []stages.EntityDescription, do func(*stages.EntityDescription)) {
		for i := range list {
			do(&list[i])
			each(list[i].Children, do)
		}
	}
	each(s.Entities, func(e *stages.EntityDescription) {
		if ids[e.Id] {
			t.Errorf("%s has the ID of another object", e.Name)
		}
		ids[e.Id] = true
	})
	links := func(e *stages.EntityDescription) (out []engine.EntityId) {
		if c, ok := componentOf[Door](e); ok {
			out = append(out, c.Linked)
		}
		if c, ok := componentOf[Elevator](e); ok {
			out = append(out, c.Door1, c.Door2)
		}
		if c, ok := componentOf[LightZone](e); ok {
			out = append(out, c.Room)
		}
		if c, ok := componentOf[RoomPart](e); ok && !c.Border {
			out = append(out, c.Room)
		}
		return out
	}
	each(s.Entities, func(e *stages.EntityDescription) {
		for _, id := range links(e) {
			if id != "" && !ids[string(id)] {
				t.Errorf("%s refers to something that is gone", e.Name)
			}
		}
	})

	// All that belongs to a room lies around it as on the fixed map.
	count := map[string]int{}
	rooms, borders := map[string]*stages.EntityDescription{}, 0
	each(s.Entities, func(e *stages.EntityDescription) {
		if r, ok := componentOf[RoomTemplate](e); ok {
			rooms[e.Id] = e
			if r.Attached == "" {
				count[e.Name]++
			}
		}
	})
	old := map[string]*stages.EntityDescription{}
	same := map[string][]*stages.EntityDescription{} // zones of several boxes share a name
	each(fixed.Entities, func(e *stages.EntityDescription) {
		old[e.Name] = e
		same[e.Name] = append(same[e.Name], e)
	})
	// seen gives an object and all its parts as the room sees them, placed by
	// Kaiju like at the start of the game.
	seen := func(e, room *stages.EntityDescription) (out []matrix.Vec3) {
		home := newTransform(room, nil)
		view := home.InverseWorldMatrix()
		var visit func(e *stages.EntityDescription, parent *matrix.Transform)
		visit = func(e *stages.EntityDescription, parent *matrix.Transform) {
			at := newTransform(e, parent)
			m := at.WorldMatrix()
			for _, p := range []matrix.Vec3{{}, {1, 0, 0}, {0, 1, 0}} {
				out = append(out, view.TransformPoint(m.TransformPoint(p)))
			}
			for i := range e.Children {
				visit(&e.Children[i], at)
			}
		}
		visit(e, nil)
		return out
	}
	alike := func(a, b []matrix.Vec3) bool { return slices.EqualFunc(a, b, near) }
	parts := 0
	each(s.Entities, func(e *stages.EntityDescription) {
		var home engine.EntityId
		if c, ok := componentOf[RoomPart](e); ok {
			if c.Border {
				borders++
				return
			}
			home = c.Room
		} else if c, ok := componentOf[LightZone](e); ok {
			home = c.Room
		} else if c, ok := componentOf[RoomTemplate](e); ok {
			if home = c.Attached; home == "" {
				home = engine.EntityId(e.Id)
			}
		} else {
			return
		}
		room := rooms[string(home)]
		now := seen(e, room)
		parts += len(now) / 3
		if _, ok := componentOf[LightZone](e); ok {
			now = now[:1] // boxes along the axes, they do not turn themselves
		}
		for _, before := range same[e.Name] {
			if alike(now, seen(before, old[room.Name])[:len(now)]) {
				return
			}
		}
		t.Errorf("%s lies differently in its room", e.Name)
	})
	if parts < 5000 {
		t.Errorf("only %d parts of rooms compared", parts)
	}
	if borders != len(plan.Doors) {
		t.Errorf("%d doors between rooms, want %d", borders, len(plan.Doors))
	}
	want := map[string]int{}
	for _, p := range plan.Rooms {
		want[a.templates[p.Template].Name]++
	}
	for name, n := range want {
		if count[name] != n {
			t.Errorf("%s is there %d times, want %d", name, count[name], n)
		}
	}

	// What belongs to no room stays.
	for _, name := range []string{"Player", "Menu", "Interaction", "ZoneLights", "Vorraum", "Flur"} {
		n := 0
		for _, e := range s.Entities {
			if e.Name == name && (name == "Flur" || near(e.Position, old[name].Position)) {
				n++
			}
		}
		if n != max(1, want[name]) {
			t.Errorf("%s is there %d times", name, n)
		}
	}
}

func TestStageWithoutRoomsStays(t *testing.T) {
	s := mainStage(t)
	var few []stages.EntityDescription
	for _, e := range s.Entities {
		if !strings.HasPrefix(e.Name, "SCP") {
			few = append(few, e)
		}
	}
	s.Entities = few[len(few)-5:]
	if err := ArrangeStage(&s, 1); err == nil || len(s.Entities) != 5 {
		t.Errorf("a stage without rooms gives %v and %d objects", err, len(s.Entities))
	}
}

// The data of the pattern must not change through its copies.
func TestCopiesAreApart(t *testing.T) {
	room := stages.EntityDescription{Id: "room", RawDataBinding: []any{&RoomTemplate{Weight: 5}}}
	door := stages.EntityDescription{Id: "door", RawDataBinding: []any{&RoomPart{Room: "room"}},
		DataBinding: []stages.EntityDataBinding{{RegistraionKey: "game.RoomPart", Fields: map[string]any{"Room": "room"}}}}
	both := stages.EntityDescription{Children: []stages.EntityDescription{room, door}}
	c := deepCopy(both)
	renew(&c)
	id := engine.EntityId(c.Children[0].Id)
	if id == "room" || c.Children[1].RawDataBinding[0].(*RoomPart).Room != id || c.Children[1].DataBinding[0].Fields["Room"] != string(id) {
		t.Errorf("the copy refers to another room: %+v", c.Children)
	}
	if both.Children[0].Id != "room" || door.RawDataBinding[0].(*RoomPart).Room != "room" || door.DataBinding[0].Fields["Room"] != "room" {
		t.Error("the pattern has changed")
	}
}

// MAP_SEED=K7M2-9QXD-4T1B prints where the rooms of a map stand.
func TestPrintMap(t *testing.T) {
	text := os.Getenv("MAP_SEED")
	if text == "" {
		t.Skip("no MAP_SEED")
	}
	seed, err := level.ParseSeed(text)
	if err != nil {
		t.Fatal(err)
	}
	s := mainStage(t)
	if err := ArrangeStage(&s, seed); err != nil {
		t.Fatal(err)
	}
	for _, e := range s.Entities {
		if _, ok := componentOf[RoomTemplate](&e); ok {
			fmt.Printf("%s %g %g %g %g\n", e.Name, e.Position.X(), e.Position.Y(), e.Position.Z(), e.Rotation.Y())
		}
	}
}
