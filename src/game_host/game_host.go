package game_host

import (
	_ "embed"
	"log/slog"
	"maps"

	"game/gameplay"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/lighting"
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
		// in Lighting (tools/light_stage.lua). It is nearly black, so cracks in
		// the rooms do not shine, and the profile makes up for it.
		dark := matrix.NewVec3(.005, .005, .005)
		view.SetSkyEnvironment(rendering.SkyEnvironment{Zenith: dark, Horizon: dark, Ground: dark, Exposure: 1})
	} else {
		slog.Error("no default view, lamps will pop while walking")
	}
	gameplay.SetStage(host, mainStage)
}

// PlaytestState reports the player to tools/playtest.lua.
func (g *GameHost) PlaytestState() map[string]any {
	state := map[string]any{}
	if p := gameplay.Active(g.host); p != nil {
		state = g.playerState(p)
	}
	track, gain := gameplay.NowPlaying(g.host)
	maps.Copy(state, map[string]any{
		"zones": gameplay.LitZones(g.host), "power": gameplay.LampPower(g.host), "vsync": gameplay.Settings.VSync, "vsyncActive": gameplay.VSyncActive(g.host), "volume": gameplay.Settings.Volume, "musicVolume": gameplay.Settings.Music,
		"rayTracing": gameplay.Settings.RayTracing, "language": gameplay.Language(), "fullscreen": g.host.Window != nil && g.host.Window.IsFullScreen(), "brightness": gameplay.Settings.Brightness, "mouse": gameplay.Settings.Mouse, "upscaler": gameplay.Settings.Upscaler, "track": track, "trackGain": gain,
	})
	if r := gameplay.ActiveRefiner(g.host); r != nil {
		state["refiner"] = map[string]any{"setting": r.SettingName(), "working": r.Working()}
	}
	if phase := gameplay.IntroPhase(g.host); phase != "" {
		state["intro"], state["talk"] = phase, gameplay.IntroTalk(g.host)
		state["guards"] = gameplay.IntroGuards(g.host)
	}
	if s := gameplay.ActiveStatue(g.host); s != nil {
		state["scp173"] = s.Report()
	}
	if game := gameplay.Running(); game != nil {
		state["seed"], state["danger"], state["opened"] = game.Seed.String(), game.Danger, game.Intro
	}
	return state
}

func (g *GameHost) playerState(p *gameplay.PlayerState) map[string]any {
	backend := ""
	if a := g.host.Audio(); a != nil {
		backend = a.BackendName()
	}
	doors := map[string]any{}
	for _, d := range gameplay.Doors(g.host) {
		doors[d.Name] = map[string]any{"open": d.Open, "moving": d.Moving(), "fraction": d.Fraction()}
	}
	target, message := "", ""
	if i := gameplay.ActiveInteraction(g.host); i != nil {
		message = i.Message
		if i.Target != nil {
			target = i.Target.Name
		} else {
			target = i.Thing
		}
	}
	bag := ""
	for _, i := range p.Bag {
		bag += i.Kind + " "
	}
	view, ok := g.host.RenderViews.Default()
	scale, exposure, edge, sharpened := matrix.Float(0), matrix.Float(0), matrix.Float(0), false
	if ok {
		exposure = view.Options().Lighting.Post.Exposure
		scale = view.Options().TemporalScale
		pass := view.Options().Lighting.Post.Passes[0]
		for _, p := range view.Options().Lighting.Post.Passes {
			if p.Effect == lighting.CameraGraph && !p.Disabled {
				edge = p.Values[0]
			}
		}
		sharpened = pass.Effect == "sharpen" && !pass.Disabled
	}
	// Lamps left over from an earlier stage would show up twice.
	lamps, moons, places := 0, 0, map[matrix.Vec3]bool{}
	for _, l := range g.host.Lighting().Lights.Cache {
		if l.IsValid() && l.Type() == rendering.LightTypeDirectional {
			moons++
		} else if l.IsValid() {
			lamps++
			places[l.WorldSpace(g.host.PrimaryCamera())] = true
		}
	}
	return map[string]any{
		"lamps": lamps, "lampPlaces": len(places), "moons": moons,
		"clustered": ok && view.Options().ClusteredLighting, "renderScale": scale, "sneakEdge": edge, "exposure": exposure, "sharpened": sharpened, "ambient": ok && view.Options().Sky.Exposure > 0,
		"audio": backend,
		"bag":   bag, "card": p.Card(), "doors": doors, "target": target, "message": message,
		"dead": p.Dead, "escaped": p.Escaped(), "played": p.Played, "upright": g.host.PrimaryCamera().Up().Y(), "meters": gameplay.Settings.Meters, "x": p.Pos.X, "y": p.Pos.Y, "z": p.Pos.Z, "yaw": p.Yaw, "pitch": p.Pitch,
		"steps": p.Steps, "onMetal": gameplay.OnMetal(g.host, p), "stamina": p.Stamina.Value, "breaths": p.Breaths, "sprinting": p.Sprinting,
		"crouch": p.Motion.Crouch, "darkness": p.Darkness(), "eyesOpen": p.Blink.Fraction(),
	}
}
