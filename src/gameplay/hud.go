package gameplay

import (
	"log/slog"

	"game/options"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/engine_entity_data/content_id"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/textures"
)

// BlinkHUD darkens the screen while the player blinks. Below the crosshair, or
// in a corner if the player prefers that, it shows how long the eyes stay open and, unless it is full, the stamina.
//
//kaiju:component game.BlinkHUD
type BlinkHUD struct {
	Width      float32            `default:"200" tip:"Width of a full meter in pixels on a 1080p screen. It grows with the screen."`
	Height     float32            `default:"14" tip:"Height of a meter in pixels on a 1080p screen."`
	Position   float32            `default:"0.7" clamp:"0.7,0,1" tip:"Height of the meters on the screen while they are in the middle, 0 is the top, 0.5 the crosshair and 1 the bottom."`
	BlinkIcon  content_id.Texture `tip:"Picture beside the blink meter."`
	SprintIcon content_id.Texture `tip:"Picture beside the stamina meter."`
	SneakIcon  content_id.Texture `tip:"Picture beside the stamina meter while crouched."`

	man            *ui.Manager
	lids           *ui.Panel
	blink, stamina meter
	sprint, sneak  *rendering.Texture
	sneaking       bool
	place          int     // of options.Meters
	shown          float32 // how visible the stamina is, 0 to 1
}

type meter struct {
	back, fill *ui.Panel
	icon       *ui.Image // nil if the picture is missing
}

type rect struct{ x, y, w, h float32 }

func (r rect) apply(p *ui.Panel) {
	p.Base().Layout().SetOffset(r.x, r.y)
	p.Base().Layout().Scale(max(r.w, 1), r.h)
}

func (h *BlinkHUD) Start(ctx engine.Context) {
	if ctx.Host.Window == nil {
		return
	}
	h.man = &ui.Manager{}
	h.man.Init(ctx.Host)
	h.lids = h.panel(0, matrix.NewColor(0, 0, 0, 0))
	h.sprint, h.sneak = loadIcon(ctx.Host, h.SprintIcon), loadIcon(ctx.Host, h.SneakIcon)
	h.blink = h.meter(loadIcon(ctx.Host, h.BlinkIcon))
	h.stamina = h.meter(h.sprint)
	ctx.Entity.OnDestroy.Add(h.man.Clear)
}

// loadIcon returns nil if there is no such picture.
func loadIcon(host *engine.Host, id content_id.Texture) *rendering.Texture {
	tex, err := host.TextureCache().Texture(string(id), textures.TextureFilterLinear)
	if err != nil {
		slog.Error("cannot load an icon", "id", id, "error", err)
		return nil
	}
	return tex
}

func (h *BlinkHUD) meter(icon *rendering.Texture) meter {
	m := meter{back: h.panel(1, matrix.Color{}), fill: h.panel(2, matrix.Color{})}
	if icon != nil {
		m.icon = h.man.Add().ToImage()
		m.icon.Init(icon)
		p := m.icon.Base().ToPanel()
		p.AllowClickThrough()
		p.EnableCSSPaint()
		p.Base().Layout().SetPositioning(ui.PositioningAbsolute)
		p.Base().Layout().SetZ(2)
	}
	return m
}

func (h *BlinkHUD) panel(z float32, color matrix.Color) *ui.Panel {
	p := h.man.Add().ToPanel()
	p.Init(nil, ui.ElementTypePanel)
	p.DontFitContent()
	p.AllowClickThrough()
	p.EnableCSSPaint() // blends in the web version too
	layout := p.Base().Layout()
	layout.SetPositioning(ui.PositioningAbsolute)
	layout.SetZ(z)
	p.SetColor(color)
	return p
}

type meterRow struct{ icon, bar rect }

// meterPlaces names the places of the meters in the options.
var meterPlaces = [options.MetersRight + 1]string{"Mitte", "Unten links", "Unten rechts"}

// row places the nth meter with its icon where the player wants the meters.
func (h *BlinkHUD) row(n int, screenW, screenH float32) meterRow {
	const icon, gap, spacing, margin = 24, 10, 34, 40
	scale := screenH / 1080
	x := (screenW - (icon+gap+h.Width)*scale) / 2
	y := screenH*h.Position + float32(n)*spacing*scale
	if h.place != options.MetersCentre { // the blink meter stays put, stamina comes on top
		x = margin * scale
		if h.place == options.MetersRight {
			x = screenW - (margin+icon+gap+h.Width)*scale
		}
		y = screenH - (margin+icon+float32(n)*spacing)*scale
	}
	return meterRow{
		icon: rect{x, y, icon * scale, icon * scale},
		bar:  rect{x + (icon+gap)*scale, y + (icon-h.Height)/2*scale, h.Width * scale, h.Height * scale},
	}
}

// draw uses opaque colors, because Kaiju blends overlapping transparent panels
// into one grey.
func (m meter) draw(r meterRow, fraction, alpha float32) {
	const border = 2
	rect{r.bar.x - border, r.bar.y - border, r.bar.w + 2*border, r.bar.h + 2*border}.apply(m.back)
	m.back.SetColor(matrix.NewColor(0.05, 0.05, 0.05, alpha))
	fill := r.bar
	fill.w *= fraction
	fill.apply(m.fill)
	if fraction <= 0 {
		alpha = 0
	}
	m.fill.SetColor(matrix.NewColor(0.7, 0.7, 0.7, alpha))
}

func (m meter) drawIcon(r meterRow, alpha float32) {
	if m.icon != nil {
		p := m.icon.Base().ToPanel()
		r.icon.apply(p)
		p.SetColor(matrix.NewColor(1, 1, 1, 0.85*alpha))
	}
}

// fadeStamina hides the stamina within a third of a second once it is full.
func fadeStamina(shown, stamina, dt float32) float32 {
	if stamina < 100 {
		dt = -dt
	}
	return min(max(shown-3*dt, 0), 1)
}

func (h *BlinkHUD) LateUpdate(ctx engine.Context, dt matrix.Float) {
	player := Active(ctx.Host)
	if h.man == nil || player == nil {
		return
	}
	w, height := float32(ctx.Host.Window.Width()), float32(ctx.Host.Window.Height())
	rect{0, 0, w, height}.apply(h.lids)
	h.lids.SetColor(matrix.NewColor(0, 0, 0, float32(player.Darkness())))

	h.place = Settings.Meters
	row := h.row(0, w, height)
	alpha := 1 - float32(player.ending())
	h.blink.draw(row, float32(player.Blink.Fraction()), alpha)
	h.blink.drawIcon(row, alpha)

	stamina := float32(player.Stamina.Value)
	h.shown = fadeStamina(h.shown, stamina, float32(dt))
	row = h.row(1, w, height)
	h.stamina.draw(row, max(stamina, 0)/100, h.shown*alpha)
	h.stamina.drawIcon(row, h.shown*alpha)
	if sneaking := player.crouched; sneaking != h.sneaking && h.stamina.icon != nil && h.sneak != nil {
		h.sneaking = sneaking
		icon := h.sprint
		if sneaking {
			icon = h.sneak
		}
		h.stamina.icon.SetTexture(icon)
	}
}
