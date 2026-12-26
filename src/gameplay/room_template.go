package gameplay

import (
	"fmt"

	"game/level"
	"kaijuengine.com/engine"
)

// RoomTemplate describes a room for the random maps of new games. The room
// stands with its middle on a grid of eight metres.
//
//kaiju:component game.RoomTemplate
type RoomTemplate struct {
	Shape    string          `default:"straight" tip:"Exits of the unturned room: end (north), straight (north, south), corner (north, east), tee (all but south) or cross."`
	Labs     bool            `tip:"Can stand in the first section, the laboratories."`
	Tunnels  bool            `tip:"Can stand in the second section, the maintenance tunnels."`
	Offices  bool            `tip:"Can stand in the third section, the offices."`
	Once     bool            `tip:"A special room. Each map has it exactly once."`
	Weight   int32           `tip:"How often an ordinary room comes up compared to others of its shape. 0 for special rooms."`
	Gate     int32           `tip:"1 for the checkpoint after the laboratories, 2 for the one after the tunnels, 0 for all others."`
	Fixed    bool            `tip:"Stays where it is, for the rooms at the start."`
	Attached engine.EntityId `tip:"This is a part of another room and moves along with it."`
	Space    string          `tip:"Boxes that no other room may touch, each as least x y z and greatest x y z in metres. tools/room_space.py measures them."`
}

// RoomPart ties a door or an elevator to a room, so that it moves along.
//
//kaiju:component game.RoomPart
type RoomPart struct {
	Room    engine.EntityId `tip:"The room this belongs to."`
	Border  bool            `tip:"An ordinary door between two rooms. Random maps put copies of such doors wherever rooms meet."`
	Tunnels bool            `tip:"This kind of door between rooms is for the tunnels and the checkpoints around them."`
}

func (r RoomTemplate) template(name string) (level.Template, error) {
	shape, err := level.ParseShape(r.Shape)
	if err != nil {
		return level.Template{}, fmt.Errorf("room %s: %w", name, err)
	}
	t := level.Template{Name: name, Shape: shape, Gate: int(r.Gate), Weight: int(r.Weight), Once: r.Once, Fixed: r.Fixed}
	for i, in := range []bool{r.Labs, r.Tunnels, r.Offices} {
		if in {
			t.Sections = append(t.Sections, i+1)
		}
	}
	if t.Boxes, err = level.ParseBoxes(r.Space); err != nil {
		return t, fmt.Errorf("room %s: %w", name, err)
	}
	return t, nil
}
