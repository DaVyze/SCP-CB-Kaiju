// Package options keeps the player's settings between sessions.
package options

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Options struct {
	VSync      bool    `json:"vsync"`
	Volume     float32 `json:"volume"`          // of sounds, 0 to 1
	Music      float32 `json:"musicVolume"`     // 0 to 1
	RayTracing int     `json:"rayTracingLevel"` // 0 is off, up to MaxRayTracing
	Language   string  `json:"language"`        // like "de", empty follows the system
	Fullscreen bool    `json:"fullscreen"`
	Mouse      float32 `json:"mouse"`      // factor for the speed of looking around
	Brightness float32 `json:"brightness"` // factor for the exposure of a stage
	Danger     int     `json:"danger"`     // last choice for a new game, Scaredy to Normal
	Intro      bool    `json:"intro"`      // last choice for a new game, whether the opening plays
	Meters     int     `json:"meters"`     // where the meters are, MetersCentre to MetersRight
	Upscaler   bool    `json:"upscaler"`   // smaller ray traced picture, rebuilt from several frames
}

// The factors reach from 1/Max to Max. Brightness stays in narrow limits,
// because the game is meant to be dark.
const (
	MaxMouse      = 4.0
	MaxBrightness = 2
)

// Places of the meters for blinking and stamina.
const (
	MetersCentre = iota // below the crosshair
	MetersLeft          // in the lower corner
	MetersRight
)

// How dangerous a game is.
const (
	Scaredy  = iota // no SCP-173 and no blackout
	Explorer        // SCP-173 roams, but nothing can hurt the player
	Normal
)

// MaxRayTracing is the highest ray tracing level.
const MaxRayTracing = 3

var Defaults = Options{VSync: true, Volume: 0.5, Music: 0.5, RayTracing: 2, Upscaler: true, Mouse: 1, Brightness: 1, Danger: Normal, Intro: true}

// Load never fails: an unreadable file gives the defaults.
func Load(path string) Options {
	data, err := os.ReadFile(path)
	if err != nil {
		return Defaults
	}
	return Parse(data)
}

// Parse never fails: broken data and missing values give the defaults.
func Parse(data []byte) Options {
	o := Defaults
	o.Music = -1
	if json.Unmarshal(data, &o) != nil {
		return Defaults
	}
	o.Volume = min(max(o.Volume, 0), 1)
	if o.Music < 0 { // older builds had one volume for everything
		o.Music = o.Volume
	}
	o.Music = min(o.Music, 1)
	o.RayTracing = min(max(o.RayTracing, 0), MaxRayTracing)
	o.Meters = min(max(o.Meters, MetersCentre), MetersRight)
	o.Danger = min(max(o.Danger, Scaredy), Normal)
	o.Mouse = min(max(o.Mouse, 1/MaxMouse), MaxMouse)
	o.Brightness = min(max(o.Brightness, 1/MaxBrightness), MaxBrightness)
	return o
}

func (o Options) Encode() ([]byte, error) { return json.MarshalIndent(o, "", "  ") }

func (o Options) Save(path string) error {
	data, err := o.Encode()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
