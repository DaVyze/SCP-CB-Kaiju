package options

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "options.json")
	want := Options{VSync: false, Volume: 0.25, Music: 0.75, RayTracing: 2, Mouse: 2, Brightness: 1.2, Fullscreen: true}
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
	with := func(change func(*Options)) Options {
		o := Defaults
		change(&o)
		return o
	}
	for text, want := range map[string]Options{
		"":                       Defaults,
		"{broken":                Defaults,
		`{"vsync":false}`:        with(func(o *Options) { o.VSync = false }),
		`{"rayTracingLevel":3}`:  with(func(o *Options) { o.RayTracing = 3 }),
		`{"rayTracingLevel":9}`:  with(func(o *Options) { o.RayTracing = 3 }),
		`{"rayTracingLevel":-1}`: with(func(o *Options) { o.RayTracing = 0 }),
		`{"rayTracing":true}`:    Defaults,                                    // switch of older builds
		`{"rayTracingLevel":0}`:  with(func(o *Options) { o.RayTracing = 0 }), // switched off by the player
		`{"upscaler":false}`:     with(func(o *Options) { o.Upscaler = false }),
		`{"meters":1}`:           with(func(o *Options) { o.Meters = MetersLeft }),
		`{"meters":-1}`:          Defaults,
		`{"meters":9}`:           with(func(o *Options) { o.Meters = MetersRight }),
		`{"danger":0}`:           with(func(o *Options) { o.Danger = Scaredy }),
		`{"danger":-1}`:          with(func(o *Options) { o.Danger = Scaredy }),
		`{"danger":7}`:           Defaults,
		`{"language":"en"}`:      with(func(o *Options) { o.Language = "en" }),
		`{"volume":7}`:           with(func(o *Options) { o.Volume, o.Music = 1, 1 }),
		`{"volume":0.2}`:         with(func(o *Options) { o.Volume, o.Music = 0.2, 0.2 }), // file of older builds
		`{"musicVolume":0}`:      with(func(o *Options) { o.Music = 0 }),
		`{"musicVolume":7}`:      with(func(o *Options) { o.Music = 1 }),
		`{"volume":-1}`:          with(func(o *Options) { o.Volume, o.Music = 0, 0 }),
		`{"fullscreen":true}`:    with(func(o *Options) { o.Fullscreen = true }),
		`{"mouse":2}`:            with(func(o *Options) { o.Mouse = 2 }),
		`{"mouse":0}`:            with(func(o *Options) { o.Mouse = 1 / MaxMouse }),
		`{"mouse":99}`:           with(func(o *Options) { o.Mouse = MaxMouse }),
		`{"brightness":9}`:       with(func(o *Options) { o.Brightness = MaxBrightness }),
		`{"brightness":0}`:       with(func(o *Options) { o.Brightness = 1 / MaxBrightness }),
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := Load(path); got != want {
			t.Errorf("%q: got %+v, want %+v", text, got, want)
		}
	}
}

func TestDefaults(t *testing.T) {
	want := Options{VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 2, Upscaler: true, Mouse: 1, Brightness: 1, Danger: Normal, Intro: true}
	if Defaults != want {
		t.Errorf("got %+v, want %+v", Defaults, want)
	}
}
