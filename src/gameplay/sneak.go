package gameplay

import (
	"log/slog"
	"math"

	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering/lighting"
)

// sneakPass is the camera pass in the lighting of a stage that darkens and
// blurs the edge of the picture. Its look is edited in Material Studio.
const sneakPass = "sneak"

// SneakEdge closes in the edge of the picture while the player is crouched.
//
//kaiju:component game.SneakEdge
type SneakEdge struct {
	Strength float32 `default:"1" clamp:"1,0,1" tip:"How strong the edge effect is when fully crouched. 0 switches it off."`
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
	light := view.Options().Lighting
	if !setSneakEdge(&light.Post.Passes, strength) {
		return
	}
	if err := view.SetLighting(light); err != nil {
		slog.Error("cannot set the sneak effect", "error", err)
	}
}
