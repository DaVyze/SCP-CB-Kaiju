package gameplay

import (
	"math"
	"testing"

	"game/level"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/matrix"
)

// The dead end past SCP-1162. Check the installed parts against the surfaces
// of endroom_opt, in room coordinates, after the map has been arranged.
func TestDeadEndMounts(t *testing.T) {
	s := mainStage(t)
	seed, err := level.ParseSeed("8Z6C-YADW-FAN7")
	if err != nil {
		t.Fatal(err)
	}
	if err = ArrangeStage(&s, seed); err != nil {
		t.Fatal(err)
	}
	find := func(list []stages.EntityDescription, name string) *stages.EntityDescription {
		t.Helper()
		for i := range list {
			if list[i].Name == name {
				return &list[i]
			}
		}
		t.Fatalf("no %s", name)
		return nil
	}
	room := find(s.Entities, "Sackgasse")
	home := newTransform(room, nil)
	local := home.InverseWorldMatrix()
	gate := find(s.Entities, "Door_Sackgasse_Tor")
	reader := newTransform(find(gate.Children, "Button1"), newTransform(gate, nil))
	p := local.TransformPoint(reader.WorldPosition())
	// The right jamb spans x=1.625..2.5625. The reader is 8.3 cm wide.
	if p.X() < 1.667 || p.X() > 2.52 || math.Abs(float64(p.Z()+3.875)) > .002 {
		t.Errorf("reader back off the jamb at %v", p)
	}
	front := local.TransformPoint(reader.WorldMatrix().TransformPoint(matrix.NewVec3(0, 0, .03)))
	if front.Z()-p.Z() < .029 {
		t.Errorf("reader facing away from the room: %v", front)
	}
	lamp := find(room.Children, "Sackgasse_Fluter_1")
	head := find(lamp.Children, "Kopf")
	pivot := newTransform(head, newTransform(lamp, home))
	housing := newTransform(find(head.Children, "Gehaeuse"), pivot)
	top := matrix.NewVec3(0, 0, 0)
	for _, z := range []matrix.Float{-.5, .5} {
		q := local.TransformPoint(housing.WorldMatrix().TransformPoint(matrix.NewVec3(0, .5, z)))
		if q.Y() > top.Y() {
			top = q
		}
	}
	// The metal lintel starts at z=-3.875, underside y=1.34375.
	if top.Z() > -3.875 || top.Z() < -4.75 || math.Abs(float64(top.Y()-1.34375)) > .004 {
		t.Errorf("floodlight does not touch lintel: %v", top)
	}
	for _, part := range []string{"Glas", "Licht"} {
		child := newTransform(find(head.Children, part), pivot)
		at := pivot.InverseWorldMatrix().TransformPoint(child.WorldPosition())
		if at.Y() > -.0175 || math.Abs(float64(at.Z())) > .001 {
			t.Errorf("%s offset from tilted face: %v", part, at)
		}
	}
}
