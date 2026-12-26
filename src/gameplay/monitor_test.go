package gameplay

import (
	"testing"

	"kaijuengine.com/matrix"
)

type fakeScreen map[string]matrix.Float

func (f fakeScreen) SetFloat(id string, value matrix.Float) error {
	f[id] = value
	return nil
}

func TestMonitorFollowsThePower(t *testing.T) {
	a, b := fakeScreen{}, fakeScreen{}
	m := Monitor{power: 1, screens: []screen{{a, 1.5}, {b, 2}}}
	m.dim(0)
	if v, ok := a["emissive"]; !ok || v != 0 || b["emissive"] != 0 {
		t.Errorf("dark screens glow with %v and %v", a, b)
	}
	m.dim(1)
	if a["emissive"] != 1.5 || b["emissive"] != 2 {
		t.Errorf("the glow does not come back: %v and %v", a, b)
	}
}
