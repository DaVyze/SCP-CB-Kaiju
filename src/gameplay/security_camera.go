package gameplay

import (
	"game/sim"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

// SecurityCamera turns its object from side to side around the vertical axis.
//
//kaiju:component game.SecurityCamera
type SecurityCamera struct {
	Swing float32 `default:"45" tip:"How far it turns to each side, in degrees. 0 keeps it still."`
	Speed float32 `default:"14" tip:"Degrees per second."`

	rest  matrix.Vec3
	sweep sim.Sweep
}

func (c *SecurityCamera) Start(ctx engine.Context) { c.rest = ctx.Entity.Transform.Rotation() }

func (c *SecurityCamera) Update(ctx engine.Context, dt matrix.Float) {
	angle := c.sweep.Update(float64(c.Speed)*float64(dt), float64(c.Swing))
	ctx.Entity.Transform.SetRotation(c.rest.Add(matrix.NewVec3(0, matrix.Float(angle), 0)))
}
