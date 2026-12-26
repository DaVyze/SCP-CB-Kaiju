package gameplay

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"

	"game/level"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/stages"
	"kaijuengine.com/matrix"
)

// ArrangeStage turns the fixed map of a stage into the map of a seed. It works
// on the description of the stage, before anything is loaded, and leaves it
// alone if there is an error.
func ArrangeStage(s *stages.Stage, seed level.Seed) error {
	a, err := newArranger(s)
	if err != nil {
		return err
	}
	plan, err := level.Generate(seed, a.templates)
	if err != nil {
		return err
	}
	return a.apply(s, plan)
}

// hasRooms tells whether a stage has rooms for a map. The opening has none.
func hasRooms(s *stages.Stage) bool {
	for _, e := range s.Entities {
		if _, ok := componentOf[RoomTemplate](&e); ok {
			return true
		}
	}
	return false
}

// roomGroup is a room with all that moves along.
type roomGroup struct {
	id     engine.EntityId
	center matrix.Vec3
	yaw    float64
	roots  []stages.EntityDescription // the room, its doors, elevators and attached rooms
	zones  []stages.EntityDescription // light zones, children of ZoneLights
}

type arranger struct {
	templates []level.Template
	groups    []roomGroup // of each template
	rest      []stages.EntityDescription
	lights    int                         // ZoneLights within rest
	doors     [4]stages.EntityDescription // between rooms, by doorKind
}

func newArranger(s *stages.Stage) (*arranger, error) {
	a := &arranger{lights: -1}
	home := map[engine.EntityId]int{} // group of each room
	attached := map[engine.EntityId]RoomTemplate{}
	places := map[engine.EntityId]stages.EntityDescription{}
	for _, e := range s.Entities {
		r, ok := componentOf[RoomTemplate](&e)
		if !ok {
			continue
		}
		id := engine.EntityId(e.Id)
		if r.Attached != "" {
			attached[id], places[id] = r, e
			continue
		}
		t, err := r.template(e.Name)
		if err != nil {
			return nil, err
		}
		home[id] = len(a.groups)
		a.templates = append(a.templates, t)
		a.groups = append(a.groups, roomGroup{id: id, center: e.Position, yaw: float64(e.Rotation.Y())})
	}
	if len(a.groups) == 0 {
		return nil, fmt.Errorf("the stage has no room templates")
	}
	for part, r := range attached {
		n, ok := home[r.Attached]
		if !ok {
			return nil, fmt.Errorf("room %s is attached to an unknown room", part)
		}
		home[part] = n
		boxes, err := level.ParseBoxes(r.Space)
		if err != nil {
			return nil, err
		}
		e, g := places[part], &a.groups[n]
		move(&e, g.center, matrix.Vec3Zero(), -g.yaw) // as seen from the unturned room
		at := func(v matrix.Float) int { return int(math.Round(float64(v))) }
		a.templates[n].Attach(boxes, at(e.Position.X()), at(e.Position.Y()), at(e.Position.Z()), at(e.Rotation.Y()))
	}
	found := [4]bool{}
	for _, e := range s.Entities {
		room := engine.EntityId(e.Id)
		if part, ok := componentOf[RoomPart](&e); ok {
			room = part.Room
			if part.Border {
				door, _ := componentOf[Door](&e)
				if n := doorKind(door.Open, part.Tunnels); !found[n] {
					found[n], a.doors[n] = true, e
				}
				continue
			}
		}
		if n, ok := home[room]; ok {
			a.groups[n].roots = append(a.groups[n].roots, e)
			continue
		}
		if _, ok := componentOf[ZoneLights](&e); ok {
			a.lights = len(a.rest)
			var others []stages.EntityDescription
			for _, z := range e.Children {
				zone, _ := componentOf[LightZone](&z)
				if n, ok := home[zone.Room]; ok {
					a.groups[n].zones = append(a.groups[n].zones, z)
				} else {
					others = append(others, z)
				}
			}
			e.Children = others
		}
		a.rest = append(a.rest, e)
	}
	if a.lights < 0 || found != [4]bool{true, true, true, true} {
		return nil, fmt.Errorf("the stage needs ZoneLights and four doors between rooms: shut and open, ordinary and for tunnels")
	}
	return a, nil
}

func doorKind(open, tunnels bool) (n int) {
	if open {
		n++
	}
	if tunnels {
		n += 2
	}
	return n
}

func (a *arranger) apply(s *stages.Stage, plan level.Plan) error {
	out := slices.Clone(a.rest)
	lights := out[a.lights]
	lights.Children = slices.Clone(lights.Children)
	for _, p := range plan.Rooms {
		g := a.groups[p.Template]
		group := deepCopy(stages.EntityDescription{Children: slices.Concat(g.roots, g.zones)})
		if p.Copy > 0 {
			renew(&group)
		}
		to := matrix.NewVec3(matrix.Float(p.X*level.Cell), g.center.Y(), matrix.Float(p.Z*level.Cell))
		for i := range group.Children {
			move(&group.Children[i], g.center, to, float64(p.Yaw)-g.yaw)
		}
		out = append(out, group.Children[:len(g.roots)]...)
		lights.Children = append(lights.Children, group.Children[len(g.roots):]...)
	}
	for i, d := range plan.Doors {
		pattern := a.doors[doorKind(d.Open, d.Tunnels)]
		door := deepCopy(pattern)
		renew(&door)
		door.Name = fmt.Sprintf("Door_Grenze_%d", i+1)
		door.Position = matrix.NewVec3(matrix.Float(d.X2*level.Cell/2), pattern.Position.Y(), matrix.Float(d.Z2*level.Cell/2))
		turnParts(door.Children, float64(d.Yaw)-float64(pattern.Rotation.Y()))
		door.Rotation = matrix.NewVec3(0, matrix.Float(d.Yaw), 0)
		out = append(out, door)
	}
	out[a.lights] = lights
	s.Entities = out
	return nil
}

// move carries an object along with its room, which turns around its middle.
func move(e *stages.EntityDescription, from, to matrix.Vec3, turn float64) {
	e.Position = turned(e.Position.Subtract(from), turn).Add(to)
	turnParts(e.Children, turn)
	e.Rotation = matrix.NewVec3(e.Rotation.X(), matrix.Float(math.Mod(float64(e.Rotation.Y())+turn+720, 360)), e.Rotation.Z())
}

// turnParts is needed because Kaiju reads the position of a part as its way
// from the parent along the axes of the world, whichever way the parent faces.
func turnParts(parts []stages.EntityDescription, turn float64) {
	for i := range parts {
		parts[i].Position = turned(parts[i].Position, turn)
		turnParts(parts[i].Children, turn)
	}
}

func turned(v matrix.Vec3, turn float64) matrix.Vec3 {
	sin, cos := math.Sincos(turn * math.Pi / 180)
	x, z := float64(v.X()), float64(v.Z())
	return matrix.NewVec3(matrix.Float(x*cos+z*sin), v.Y(), matrix.Float(z*cos-x*sin))
}

// renew gives objects new IDs. References among them follow.
func renew(e *stages.EntityDescription) {
	ids := stages.RegenerateEntityIds(e)
	stages.RewriteEntityIdReferences(e, ids) // finished components of release builds
	var fields func(e *stages.EntityDescription)
	fields = func(e *stages.EntityDescription) {
		for _, b := range e.DataBinding {
			for name, v := range b.Fields {
				if text, ok := v.(string); ok && ids[engine.EntityId(text)] != "" {
					b.Fields[name] = string(ids[engine.EntityId(text)])
				}
			}
		}
		for i := range e.Children {
			fields(&e.Children[i])
		}
	}
	fields(e)
}

// deepCopy leaves nothing in common that moving or renewing changes.
func deepCopy(e stages.EntityDescription) stages.EntityDescription {
	e.DataBinding = slices.Clone(e.DataBinding)
	for i := range e.DataBinding {
		fields := map[string]any{}
		for name, v := range e.DataBinding[i].Fields {
			fields[name] = v
		}
		e.DataBinding[i].Fields = fields
	}
	e.RawDataBinding = slices.Clone(e.RawDataBinding)
	for i, v := range e.RawDataBinding {
		if p := reflect.ValueOf(v); p.Kind() == reflect.Pointer && !p.IsNil() {
			fresh := reflect.New(p.Type().Elem())
			fresh.Elem().Set(p.Elem())
			e.RawDataBinding[i] = fresh.Interface()
		}
	}
	e.Children = slices.Clone(e.Children)
	for i := range e.Children {
		e.Children[i] = deepCopy(e.Children[i])
	}
	return e
}

// componentOf reads a component from the description of an object. Builds for
// development hold it by its field names, release builds as a finished value.
func componentOf[T any](e *stages.EntityDescription) (out T, ok bool) {
	for _, v := range e.RawDataBinding {
		switch c := v.(type) {
		case T:
			return c, true
		case *T:
			return *c, true
		}
	}
	key := "game." + reflect.TypeFor[T]().Name()
	for _, b := range e.DataBinding {
		if b.RegistraionKey == key {
			data, err := json.Marshal(b.Fields)
			return out, err == nil && json.Unmarshal(data, &out) == nil
		}
	}
	return out, false
}
