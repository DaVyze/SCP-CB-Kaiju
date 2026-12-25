package gameplay

import (
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/lighting"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

// Moonlight shines on a light zone in the open, down along its object. It
// exists only while the zone is lit: Kaiju gives a directional light one of its
// 20 places and draws its shadows of the whole map even at brightness 0.
//
//kaiju:component game.Moonlight
type Moonlight struct {
	Zone      string      `tip:"Name of the light zone. The moon sets while its doors are closed."`
	Color     matrix.Vec3 `default:"0.55,0.68,1" tip:"Red, green and blue of the light."`
	Intensity float32     `default:"0.5" tip:"Brightness of the light."`

	light *lighting.LightEntry
}

func (m *Moonlight) Start(ctx engine.Context) {
	host := ctx.Host
	ctx.Entity.OnDestroy.Add(func() { m.set(host) })
}

func (m *Moonlight) Update(ctx engine.Context, _ matrix.Float) {
	host := ctx.Host
	if host.Window == nil {
		return
	}
	share := matrix.Float(LitZones(host)[m.Zone])
	if share == 0 {
		m.set(host)
		return
	}
	if m.light == nil {
		light := rendering.NewLight(host.Window.GpuInstance.PrimaryDevice(), host.AssetDatabase(), host.MaterialCache(), rendering.LightTypeDirectional)
		light.SetDirection(ctx.Entity.Transform.Up().Negative())
		light.SetDiffuse(m.Color)
		light.SetSpecular(m.Color)
		light.SetCastsShadows(true)
		m.light = host.Lighting().Lights.Add(&ctx.Entity.Transform, light)
	}
	m.light.SetIntensity(matrix.Float(m.Intensity) * share)
}

func (m *Moonlight) set(host *engine.Host) {
	if m.light != nil {
		host.Lighting().Lights.Remove(m.light)
		m.light = nil
	}
}
