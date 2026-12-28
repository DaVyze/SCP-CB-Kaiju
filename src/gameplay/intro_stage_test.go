package gameplay

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"kaijuengine.com/engine/stages"
)

func TestIntroDoorButtons(t *testing.T) {
	data, err := os.ReadFile("../../Content/Intro.stage")
	if err != nil {
		t.Fatal(err)
	}
	var j stages.StageJson
	if err = json.Unmarshal(data, &j); err != nil {
		t.Fatal(err)
	}
	var s stages.Stage
	s.FromMinimized(j)
	// The escort opens the final door. The player cannot close any door on the route.
	for _, name := range []string{"Trakt_West_Sued", "Tunnel", "Werkstatt", "Wartebereich", "Treppe", "Vorraum"} {
		t.Run(name, func(t *testing.T) {
			for i := range s.Entities {
				e := &s.Entities[i]
				if e.Name != "Door_"+name {
					continue
				}
				d, ok := componentOf[Door](e)
				if !ok || !d.Locked || d.Open != (name != "Vorraum" && name != "Treppe") {
					t.Errorf("unexpected door state: %+v", d)
				}
				buttons := 0
				for _, c := range e.Children {
					if strings.HasPrefix(c.Name, "Button") && len(c.Children) > 0 {
						buttons++
					}
				}
				if buttons != 2 {
					t.Errorf("got %d buttons, want 2", buttons)
				}
				return
			}
			t.Fatal("missing door")
		})
	}
}
