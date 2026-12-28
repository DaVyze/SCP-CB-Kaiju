package gameplay

import (
	"testing"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

func TestOfficeQuietUntilLeaving(t *testing.T) {
	s := mainStage(t)
	if err := ArrangeStage(&s, 173); err != nil {
		t.Fatal(err)
	}
	var b Breach
	var origin matrix.Vec3
	names := map[engine.EntityId]string{}
	for i := range s.Entities {
		e := &s.Entities[i]
		names[engine.EntityId(e.Id)] = e.Name
		if c, ok := componentOf[Breach](e); ok {
			b, origin = c, e.Position
		}
	}
	if names[b.Bridge] != "Door_Steg" || names[b.Exit] != "Door_Nord" || names[b.Lead] != "Flucht_1" || names[b.Trail] != "Flucht_2" {
		t.Fatalf("office references lost after arranging the map: %+v", b)
	}
	for _, at := range []matrix.Vec3{{20, 1.8, -9}, {13, 1.8, -3}, {8, 1.8, -.25}, {2, 1.8, -.25}, {0, .3, 2}, {0, .3, 10}} {
		power, loose := b.afterIntro(300, origin, at)
		if power != 1 || loose {
			t.Errorf("after waiting at %v: light %v, loose %t", at, power, loose)
		}
	}
	if _, loose := b.afterIntro(300, origin, matrix.NewVec3(0, .3, 13)); !loose {
		t.Error("never starts hunting")
	}
}

func TestOfficeSave(t *testing.T) {
	for _, progress := range []float32{0, 1.2, -1} {
		h := saveScene(t)
		running.Intro = true
		breaches[h].office = progress
		s := newSave(h)
		breaches[h].office = 99
		s.restore(h)
		if breaches[h].office != progress {
			t.Errorf("office progress %v lost on load", progress)
		}
	}
}
