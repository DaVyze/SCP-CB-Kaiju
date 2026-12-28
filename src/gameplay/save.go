package gameplay

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"

	"game/level"
	"game/locale"
	"game/options"
	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

const (
	savedText   = "Gespeichert"
	saveText    = "Spiel speichern"
	notNowText  = "Jetzt nicht möglich"
	oldSaveText = "Der Spielstand passt nicht zu dieser Version. Die Anlage beginnt von vorn."
)

// saveVersion changes when older saved games cannot be read any more.
const saveVersion = 1

// Save is a saved game. The seed gives the map, so only what the player changed
// is stored. Objects go by their place on that map.
type Save struct {
	Version    int                 `json:"version"`
	Seed       string              `json:"seed"`
	Danger     int                 `json:"danger"`
	Intro      bool                `json:"intro,omitempty"`
	Played     float64             `json:"played"`
	Pos        [3]float32          `json:"pos"`
	Yaw        float64             `json:"yaw"`
	Pitch      float64             `json:"pitch"`
	Crouched   bool                `json:"crouched"`
	Stamina    float64             `json:"stamina"`
	Bag        []string            `json:"bag"`
	Items      map[string]saveItem `json:"items"`
	Doors      map[string]bool     `json:"doors"` // true is open
	Lifts      map[string]int      `json:"lifts"` // floor
	Refiner    int32               `json:"refiner"`
	Left       bool                `json:"left"`  // the peaceful area
	Alarm      float32             `json:"alarm"` // seconds since then
	Loose      bool                `json:"loose"` // SCP-173
	Office     float32             `json:"office,omitempty"`
	Statue     [3]float32          `json:"statue"`
	StatueTurn float64             `json:"statueTurn"`
}

type saveItem struct {
	Pos  [3]float32 `json:"pos"`
	Gone bool       `json:"gone,omitempty"`
}

func triple(v box3d.Vec3) [3]float32 { return [3]float32{v.X, v.Y, v.Z} }
func point(v [3]float32) box3d.Vec3  { return box3d.Vec3{X: v[0], Y: v[1], Z: v[2]} }

// placeKey names an object by its place, which only depends on the seed.
func placeKey(name string, at matrix.Vec3) string {
	tenth := func(v matrix.Float) int { return int(math.Round(float64(v) * 10)) }
	return fmt.Sprintf("%s@%d,%d,%d", name, tenth(at.X()), tenth(at.Y()), tenth(at.Z()))
}

// canSave tells whether the game is in a state that can be stored: nothing
// moves that would be lost half way.
func canSave(host *engine.Host) bool {
	player := Active(host)
	if running == nil || player == nil || player.Dead || player.escape != nil || intros[host] != nil {
		return false
	}
	for _, e := range elevators[host] {
		if e.lift.Moving {
			return false
		}
	}
	r := ActiveRefiner(host)
	return r == nil || !r.Working()
}

func newSave(host *engine.Host) *Save {
	p := Active(host)
	s := &Save{Version: saveVersion, Seed: running.Seed.String(), Danger: running.Danger, Intro: running.Intro, Played: p.Played, Pos: triple(p.Pos),
		Yaw: p.Yaw, Pitch: p.Pitch, Crouched: p.crouched, Stamina: p.Stamina.Value,
		Items: map[string]saveItem{}, Doors: map[string]bool{}, Lifts: map[string]int{}}
	for _, i := range p.Bag {
		s.Bag = append(s.Bag, i.Key)
	}
	for _, i := range Items(host) {
		if !i.Held {
			s.Items[i.Key] = saveItem{triple(i.Pos), i.Gone}
		}
	}
	for _, d := range Doors(host) {
		s.Doors[d.key()] = d.Open
	}
	for _, e := range elevators[host] {
		s.Lifts[e.key()] = e.lift.At
	}
	if r := ActiveRefiner(host); r != nil {
		s.Refiner = r.Setting
	}
	if b := breaches[host]; b != nil {
		s.Office = b.office
		s.Left, s.Alarm, s.Loose = b.left, b.time, b.loose
	}
	if t := ActiveStatue(host); t != nil {
		s.Statue, s.StatueTurn = triple(t.Pos), t.Yaw
	}
	return s
}

// parseSave reads a saved game. Without an error it can be played.
func parseSave(data []byte) (*Save, *Game, error) {
	s := &Save{}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, nil, err
	}
	if s.Version != saveVersion {
		return nil, nil, fmt.Errorf("saved game of version %d", s.Version)
	}
	seed, err := level.ParseSeed(s.Seed)
	if err != nil {
		return nil, nil, err
	}
	if s.Danger < options.Scaredy || s.Danger > options.Normal {
		return nil, nil, errors.New("unknown danger in the saved game")
	}
	return s, &Game{Seed: seed, Danger: s.Danger, Intro: s.Intro, load: s}, nil
}

// saveGame writes the running game over the last one.
func saveGame(host *engine.Host) error {
	data, err := json.Marshal(newSave(host))
	if err != nil {
		return err
	}
	return storeSave(data)
}

// savedGame gives the stored game, or nil.
func savedGame() *Game {
	data, err := loadSave()
	if err != nil || len(data) == 0 {
		return nil
	}
	_, game, err := parseSave(data)
	if err != nil {
		slog.Warn("cannot use the saved game", "error", err)
		return nil
	}
	return game
}

// fits tells whether the map still is the one of the saved game. A newer
// version of the game can build another one from the same seed.
func (s *Save) fits(host *engine.Host) bool {
	if len(s.Doors) != len(Doors(host)) {
		return false
	}
	for _, d := range Doors(host) {
		if _, ok := s.Doors[d.key()]; !ok {
			return false
		}
	}
	return true
}

// restore puts a new game into the state of a saved one, once all objects have
// started.
func (s *Save) restore(host *engine.Host) {
	if !s.fits(host) {
		slog.Warn("the saved game belongs to another map")
		if i := ActiveInteraction(host); i != nil {
			i.Message, i.showTime = locale.T(oldSaveText), 8
		}
		return
	}
	p := Active(host)
	p.Pos, p.Yaw, p.Pitch, p.Played, p.crouched, p.Stamina.Value = point(s.Pos), s.Yaw, s.Pitch, s.Played, s.Crouched, s.Stamina
	p.safe = [2]box3d.Vec3{p.Pos, p.Pos}
	known := map[string]*ItemState{}
	for _, i := range Items(host) {
		known[i.Key] = i
		if at, ok := s.Items[i.Key]; ok {
			i.Pos, i.Gone, i.settled = point(at.Pos), at.Gone, true
			i.show()
		}
	}
	for _, key := range s.Bag {
		if i := known[key]; i != nil {
			i.Gone, i.settled = false, true
			p.take(i)
		}
	}
	for _, d := range Doors(host) {
		hold := d.Hold
		d.Door = sim.NewDoor(s.Doors[d.key()])
		d.Hold = hold
		d.place()
	}
	for _, e := range elevators[host] {
		e.lift.At = s.Lifts[e.key()]
	}
	if r := ActiveRefiner(host); r != nil {
		r.Setting = min(max(s.Refiner, 0), int32(len(refinerSettings)-1))
	}
	if b := breaches[host]; b != nil {
		b.office = s.Office
		if s.Loose {
			b.power = 1
		}
		b.left, b.time, b.loose = s.Left, s.Alarm, s.Loose
	}
	if t := ActiveStatue(host); t != nil {
		t.Pos, t.Yaw, t.Loose = point(s.Statue), s.StatueTurn, s.Loose
	}
}
