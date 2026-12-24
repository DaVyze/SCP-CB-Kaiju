package game_host

import (
	_ "embed"
	"log/slog"

	"game/gameplay"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
	"kaijuengine.com/rendering"
)

//go:embed input_actions.json
var inputActions []byte

type GameHost struct {
	host *engine.Host
}

func NewGameHost(host *engine.Host) *GameHost {
	config, err := hid.ParseActionConfig(inputActions)
	if err == nil {
		host.Input, err = hid.NewActionMap(config)
	}
	if err != nil {
		slog.Error("invalid game_host/input_actions.json", "error", err)
		host.Close()
	}
	gameplay.ApplySettings(host)
	return &GameHost{host: host}
}

func (g *GameHost) MainLoaded(host *engine.Host, mainStage stages.LoadResult) {
	// Without this Kaiju lights every surface with only the four lamps nearest
	// to the camera, so walls switch on and off while walking. Newer versions
	// can set it in the lighting profile (shadows.clustered), this one cannot.
	if view, ok := host.RenderViews.Default(); ok {
		view.SetClusteredLighting(true)
		// Kaiju applies the skylight of the lighting profile only to views with
		// a sky. This neutral one switches it on, color and intensity are tuned
		// in Lighting (tools/light_stage.lua).
		white := matrix.Vec3One()
		view.SetSkyEnvironment(rendering.SkyEnvironment{Zenith: white, Horizon: white, Ground: white, Exposure: 1})
	} else {
		slog.Error("no default view, lamps will pop while walking")
	}
	gameplay.SetStage(host, mainStage)
}

// PlaytestState reports the player to tools/playtest.lua.
func (g *GameHost) PlaytestState() map[string]any {
	p := gameplay.Active(g.host)
	if p == nil {
		return map[string]any{"vsync": gameplay.Settings.VSync, "volume": gameplay.Settings.Volume, "rayTracing": gameplay.Settings.RayTracing}
	}
	backend := ""
	if a := g.host.Audio(); a != nil {
		backend = a.BackendName()
	}
	view, ok := g.host.RenderViews.Default()
	return map[string]any{
		"clustered": ok && view.Options().ClusteredLighting, "ambient": ok && view.Options().Sky.Exposure > 0,
		"audio": backend, "vsync": gameplay.Settings.VSync, "volume": gameplay.Settings.Volume, "rayTracing": gameplay.Settings.RayTracing,
		"x": p.Pos.X, "y": p.Pos.Y, "z": p.Pos.Z, "yaw": p.Yaw, "pitch": p.Pitch,
		"steps": p.Steps, "stamina": p.Stamina.Value, "sprinting": p.Sprinting,
		"crouch": p.Motion.Crouch, "darkness": p.Blink.Darkness(), "eyesOpen": p.Blink.Fraction(),
	}
}
