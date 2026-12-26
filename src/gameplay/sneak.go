package gameplay

import (
	"log/slog"
	"math"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/engine_entity_data/content_id"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
	"kaijuengine.com/rendering/lighting"
)

// sneakPass is the camera pass in the lighting of a stage that darkens and
// blurs the edge of the picture. Its look is edited in Material Studio.
const sneakPass = "sneak"

// SneakEdge closes in the edge of the picture while the player is crouched.
//
//kaiju:component game.SneakEdge
type SneakEdge struct {
	Strength float32            `default:"1" clamp:"1,0,1" tip:"How strong the edge effect is when fully crouched. 0 switches it off."`
	Picture  content_id.Texture `tip:"Dark edge for the browser version. Kaiju draws no camera effects there."`

	cover *cover
}

// cameraEffects tells whether the engine draws the passes of the camera.
var cameraEffects = !browser

func (s *SneakEdge) Start(ctx engine.Context) {
	if cameraEffects || ctx.Host.Window == nil {
		return
	}
	s.cover = newCover(ctx.Host, loadIcon(ctx.Host, s.Picture))
	if s.cover != nil {
		ctx.Entity.OnDestroy.Add(s.cover.man.Clear)
	}
}

// cover is a picture over the whole screen, below the meters.
type cover struct {
	man   ui.Manager
	image *ui.Panel
}

func newCover(host *engine.Host, picture *rendering.Texture) *cover {
	if picture == nil {
		return nil
	}
	c := &cover{}
	c.man.Init(host)
	image := c.man.Add().ToImage()
	image.Init(picture)
	c.image = image.Base().ToPanel()
	c.image.AllowClickThrough()
	c.image.EnableCSSPaint()
	c.image.Base().Layout().SetPositioning(ui.PositioningAbsolute)
	c.image.Base().Layout().SetZ(0) // nothing below 0 is drawn
	return c
}

func (c *cover) draw(host *engine.Host, alpha float32) {
	rect{0, 0, float32(host.Window.Width()), float32(host.Window.Height())}.apply(c.image)
	c.image.SetColor(matrix.NewColor(1, 1, 1, alpha))
}

// setSneakEdge reports whether the pass had to change. It is skipped at 0, so
// it costs nothing while standing.
func setSneakEdge(passes *lighting.CameraStack, strength float32) bool {
	for i := range passes {
		p := &passes[i]
		if p.ID != sneakPass {
			continue
		}
		before := *p
		p.Disabled = strength <= 0
		if !p.Disabled {
			p.Values[0] = matrix.Float(strength)
		}
		return *p != before
	}
	return false
}

func (s *SneakEdge) LateUpdate(ctx engine.Context, _ matrix.Float) {
	player := Active(ctx.Host)
	view, ok := ctx.Host.RenderViews.Default()
	if player == nil || !ok {
		return
	}
	// Crouching eases out without ever quite ending, so use whole percents.
	strength := s.Strength * float32(math.Round(player.Motion.Crouch*100)/100)
	if s.cover != nil {
		s.cover.draw(ctx.Host, strength)
		return
	}
	light := view.Options().Lighting
	if !setSneakEdge(&light.Post.Passes, strength) {
		return
	}
	if err := view.SetLighting(light); err != nil {
		slog.Error("cannot set the sneak effect", "error", err)
	}
}
