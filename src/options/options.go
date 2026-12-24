// Package options keeps the player's settings between sessions.
package options

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Options struct {
	VSync      bool    `json:"vsync"`
	Volume     float32 `json:"volume"`          // 0 to 1
	RayTracing int     `json:"rayTracingLevel"` // 0 is off, up to MaxRayTracing
}

// MaxRayTracing is the highest ray tracing level.
const MaxRayTracing = 3

var Defaults = Options{VSync: true, Volume: 0.5, RayTracing: 2}

// Load never fails: unreadable files and missing values give the defaults.
func Load(path string) Options {
	o := Defaults
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &o) != nil {
		return Defaults
	}
	o.Volume = min(max(o.Volume, 0), 1)
	o.RayTracing = min(max(o.RayTracing, 0), MaxRayTracing)
	return o
}

func (o Options) Save(path string) error {
	data, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
