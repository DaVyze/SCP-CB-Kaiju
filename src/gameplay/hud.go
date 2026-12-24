package gameplay

import (
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/matrix"
)

// BlinkHUD darkens the screen while the player blinks and shows how long the
// eyes stay open. Place and size follow the original meter.
//
//kaiju:component game.BlinkHUD
type BlinkHUD struct {
	Width  float32 `default:"200" tip:"Width of the full meter in pixels."`
	Height float32 `default:"14" tip:"Height of the meter in pixels."`

	man              *ui.Manager
	lids, back, fill *ui.Panel
}

func (h *BlinkHUD) Start(ctx engine.Context) {
	if ctx.Host.Window == nil {
		return
	}
	h.man = &ui.Manager{}
	h.man.Init(ctx.Host)
	h.lids = h.panel(0, matrix.NewColor(0, 0, 0, 0))
	h.back = h.panel(1, matrix.NewColor(0.1, 0.1, 0.1, 0.8))
	h.fill = h.panel(2, matrix.NewColor(0.85, 0.85, 0.85, 1))
	ctx.Entity.OnDestroy.Add(h.man.Clear)
}

func (h *BlinkHUD) panel(z float32, color matrix.Color) *ui.Panel {
	p := h.man.Add().ToPanel()
	p.Init(nil, ui.ElementTypePanel)
	p.DontFitContent()
	p.AllowClickThrough()
	layout := p.Base().Layout()
	layout.SetPositioning(ui.PositioningAbsolute)
	layout.SetZ(z)
	p.SetColor(color)
	return p
}

func (h *BlinkHUD) LateUpdate(ctx engine.Context, _ matrix.Float) {
	player := Active(ctx.Host)
	if h.man == nil || player == nil {
		return
	}
	w, height := float32(ctx.Host.Window.Width()), float32(ctx.Host.Window.Height())
	h.lids.Base().Layout().Scale(w, height)
	h.lids.SetColor(matrix.NewColor(0, 0, 0, float32(player.Blink.Darkness())))
	const border = 3
	x, y := float32(80), height-95
	h.back.Base().Layout().SetOffset(x-border, y-border)
	h.back.Base().Layout().Scale(h.Width+2*border, h.Height+2*border)
	h.fill.Base().Layout().SetOffset(x, y)
	h.fill.Base().Layout().Scale(max(h.Width*float32(player.Blink.Fraction()), 1), h.Height)
}
