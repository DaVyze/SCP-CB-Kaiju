package gameplay

import (
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

// AimedLight points a spotlight where its parent points, straight down from
// it. Kaiju aims lights by their own rotation alone and ignores the parent.
//
//kaiju:component game.AimedLight
type AimedLight struct{}

func (a *AimedLight) Start(ctx engine.Context) { aim(ctx.Entity) }

// Update follows lamps that swing.
func (a *AimedLight) Update(ctx engine.Context, _ matrix.Float) { aim(ctx.Entity) }

func aim(light *engine.Entity) {
	if light.Parent != nil {
		light.Transform.SetRotation(light.Parent.Transform.WorldRotation())
	}
}
