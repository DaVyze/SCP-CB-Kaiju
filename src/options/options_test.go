package options

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "options.json")
	want := Options{VSync: false, Volume: 0.25, RayTracing: 2}
	if err := want.Save(path); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestLoadKeepsDefaultsForBadFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "options.json")
	if got := Load(path); got != Defaults {
		t.Errorf("missing file: %+v", got)
	}
	for text, want := range map[string]Options{
		"":                       {VSync: true, Volume: 0.5},
		"{broken":                {VSync: true, Volume: 0.5},
		`{"vsync":false}`:        {VSync: false, Volume: 0.5},
		`{"rayTracingLevel":3}`:  {VSync: true, Volume: 0.5, RayTracing: 3},
		`{"rayTracingLevel":9}`:  {VSync: true, Volume: 0.5, RayTracing: 3},
		`{"rayTracingLevel":-1}`: {VSync: true, Volume: 0.5, RayTracing: 0},
		`{"rayTracing":true}`:    {VSync: true, Volume: 0.5}, // switch of older builds
		`{"volume":7}`:           {VSync: true, Volume: 1},
		`{"volume":-1}`:          {VSync: true, Volume: 0},
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := Load(path); got != want {
			t.Errorf("%q: got %+v, want %+v", text, got, want)
		}
	}
}
