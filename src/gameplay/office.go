package gameplay

import (
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
)

// officeChase follows the authored starting positions under the bridge.
// The north door opens for the staff but remains locked to the player.
type officeChase struct {
	bridge, exit *DoorState
	staff        [2]*FigureState
	paths        [2]route
}

func (b *Breach) officeScene(host *engine.Host) *officeChase {
	c := &officeChase{}
	for _, d := range Doors(host) {
		switch d.id {
		case b.Bridge:
			c.bridge = d
		case b.Exit:
			c.exit = d
		}
	}
	if c.bridge == nil || c.exit == nil {
		return nil
	}
	end := engine.PhysicsVector(c.exit.Pos)
	for i, id := range []engine.EntityId{b.Lead, b.Trail} {
		f := figures[host][id]
		if f == nil {
			return nil
		}
		c.staff[i] = f
		// Emerge from below the bridge, turn towards the door and pass through it.
		out := box3d.Add(end, box3d.Vec3{Z: -.55})
		c.paths[i] = newRoute([]box3d.Vec3{
			f.Pos,
			{X: f.Pos.X, Y: end.Y, Z: end.Z + 1.6},
			{X: end.X, Y: end.Y, Z: end.Z + .55},
			out,
		})
	}
	return c
}

func (b *Breach) chase(host *engine.Host, state *breachState, player *PlayerState, dt float32) {
	if b.scene == nil {
		b.scene = b.officeScene(host)
	}
	c := b.scene
	statue := ActiveStatue(host)
	if c == nil || statue == nil {
		return
	}
	if state.office == 0 {
		// Once across, closing the door behind us is fine.
		if player.Pos.X >= float32(c.bridge.Pos.X()) && c.bridge.Fraction() < .5 {
			return
		}
		// Wait for a view over the railing. Opening the door and walking away
		// should not spend the encounter behind the player's back.
		v := player.view(host)
		target := box3d.Add(engine.PhysicsVector(c.exit.Pos), box3d.Vec3{Y: .85, Z: 1})
		if v.closed || !v.sees(target) {
			return
		}
		c.exit.open()
	}
	state.office += dt
	speed := max(.1, b.RunSpeed)
	metres := state.office * speed
	for i, id := range []engine.EntityId{b.Lead, b.Trail} {
		path := c.paths[i]
		walking := metres < path.length()
		draw(host.EntityById(id), walking)
		if walking {
			c.staff[i].Step(path.at(metres), path.at(metres+.3), float64(dt))
		}
	}
	// Keep the last runner ahead even with a short delay or slow staff.
	path := c.paths[1]
	distance := min((state.office-max(0, b.PursuitDelay))*speed*1.25, metres-.55)
	if distance >= path.length() {
		if metres < c.paths[0].length() {
			return
		}
		c.exit.shut()
		state.office = -1
		statue.Pos.Y = hiddenStatueY
	} else if distance > 0 {
		statue.Pos = path.at(distance)
		statue.Pos.Y += bodyHeight
		statue.Yaw, _ = yawTo(statue.Pos, path.at(distance+.3))
	}
}
