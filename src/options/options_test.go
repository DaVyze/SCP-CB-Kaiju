package options

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "options.json")
	want := Options{VSync: false, Volume: 0.25, Music: 0.75, RayTracing: 2}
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
		"":                       {VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 2, Upscaler: true},
		"{broken":                {VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 2, Upscaler: true},
		`{"vsync":false}`:        {VSync: false, Volume: 0.5, Music: 0.5, RayTracing: 2, Upscaler: true},
		`{"rayTracingLevel":3}`:  {VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 3, Upscaler: true},
		`{"rayTracingLevel":9}`:  {VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 3, Upscaler: true},
		`{"rayTracingLevel":-1}`: {VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 0, Upscaler: true},
		`{"rayTracing":true}`:    {VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 2, Upscaler: true}, // switch of older builds
		`{"rayTracingLevel":0}`:  {VSync: true, Volume: 0.5, Music: 0.5, Upscaler: true},                // switched off by the player
		`{"upscaler":false}`:     {VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 2},
		`{"language":"en"}`:      {VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 2, Upscaler: true, Language: "en"},
		`{"volume":7}`:           {VSync: true, Volume: 1, Music: 1, RayTracing: 2, Upscaler: true},
		`{"volume":0.2}`:         {VSync: true, Volume: 0.2, Music: 0.2, RayTracing: 2, Upscaler: true}, // file of older builds
		`{"musicVolume":0}`:      {VSync: true, Volume: 0.5, RayTracing: 2, Upscaler: true},
		`{"musicVolume":7}`:      {VSync: true, Volume: 0.5, Music: 1, RayTracing: 2, Upscaler: true},
		`{"volume":-1}`:          {VSync: true, Volume: 0, Music: 0, RayTracing: 2, Upscaler: true},
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := Load(path); got != want {
			t.Errorf("%q: got %+v, want %+v", text, got, want)
		}
	}
}
