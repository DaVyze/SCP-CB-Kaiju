package gameplay

import (
	"encoding/json"
	"testing"

	"game/sim"
	"kaijuengine.com/box3d"
	"kaijuengine.com/engine"
	"kaijuengine.com/matrix"
)

// saveScene is a small game without a picture.
func saveScene(t *testing.T) *engine.Host {
	t.Helper()
	host := &engine.Host{}
	active[host] = newPlayerState(vec(0, .3, 0), 0, func() float64 { return 0 })
	for n, kind := range []string{"Card1", "Paper", "Card2"} {
		i := newItem(kind, vec(float32(n), 0, 0))
		i.Key, i.settled = kind, true
		i.Gone = kind == "Card2"
		items[host] = append(items[host], i)
	}
	for n := range 2 {
		doors[host] = append(doors[host], &DoorState{Door: sim.NewDoor(false), Name: "Door", Pos: matrix.NewVec3(matrix.Float(n), 0, 0)})
	}
	elevators[host] = []*Elevator{{}}
	refiners[host] = &RefinerState{}
	breaches[host] = &breachState{power: 1}
	statues[host] = &Statue{}
	before := running
	running = &Game{Seed: 5, Danger: 1}
	t.Cleanup(func() {
		running = before
		delete(active, host)
		delete(items, host)
		delete(doors, host)
		delete(elevators, host)
		delete(refiners, host)
		delete(breaches, host)
		delete(statues, host)
	})
	return host
}

func TestSaveAndRestore(t *testing.T) {
	old := saveScene(t)
	p := Active(old)
	p.Pos, p.Yaw, p.Pitch, p.Played, p.crouched, p.Stamina.Value = vec(4, 5, 6), 30, -10, 99, true, 40
	p.take(items[old][0])
	items[old][1].Pos = vec(7, 0, 7)
	items[old][2].Gone, items[old][2].Pos = false, vec(1, 1, 1)
	doors[old][1].Door = sim.NewDoor(true)
	elevators[old][0].lift.At = 1
	refiners[old].Setting = 3
	*breaches[old] = breachState{power: 1, loose: true, left: true, time: 12, office: -1}
	statues[old].Pos, statues[old].Yaw = vec(3, 0, 3), 45
	if !canSave(old) {
		t.Fatal("cannot save")
	}
	want := newSave(old)
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	_, game, err := parseSave(data)
	if err != nil || game.Seed != 5 || game.Danger != 1 {
		t.Fatal(game, err)
	}

	host := saveScene(t)
	game.load.restore(host)
	got, _ := json.Marshal(newSave(host))
	if string(got) != string(data) {
		t.Errorf("restored\n%s, saved\n%s", got, data)
	}
	if doors[host][1].Fraction() != 1 || doors[host][0].Fraction() != 0 {
		t.Error("the doors are not where they were")
	}
	if Active(host).Card() != 1 || !statues[host].Loose {
		t.Error("card or SCP-173 got lost")
	}
}

func TestSaveOfOtherMap(t *testing.T) {
	host := saveScene(t)
	s := newSave(host)
	s.Pos = [3]float32{50, 50, 50}
	doors[host][0].Pos = matrix.NewVec3(9, 0, 0)
	s.restore(host)
	if Active(host).Pos != (box3d.Vec3{Y: .3}) {
		t.Error("the player was put into a map that is not theirs")
	}
}

func TestNoSaveHalfWay(t *testing.T) {
	host := saveScene(t)
	for name, change := range map[string]func(on bool){
		"dead":    func(on bool) { Active(host).Dead = on },
		"in lift": func(on bool) { elevators[host][0].lift.Moving = on },
		"SCP-914": func(on bool) { refiners[host].time = map[bool]float64{true: 1}[on] },
	} {
		change(true)
		if canSave(host) {
			t.Errorf("%s: can save", name)
		}
		change(false)
	}
	if !canSave(host) {
		t.Error("cannot save when all is quiet")
	}
}

func TestBrokenSave(t *testing.T) {
	for _, text := range []string{"", "{", "{}", `{"version":1,"seed":"U"}`, `{"version":1,"seed":"5","danger":9}`, `{"version":99,"seed":"5"}`} {
		if _, game, err := parseSave([]byte(text)); err == nil || game != nil {
			t.Errorf("%q can be played", text)
		}
	}
}
