package gameplay

import (
	"testing"

	"kaijuengine.com/box3d"
	"kaijuengine.com/matrix"
)

func newItem(kind string, at box3d.Vec3) *ItemState {
	t := &matrix.Transform{}
	t.SetupRawTransform()
	return &ItemState{Item: Item{Kind: kind}, Pos: at, place: t}
}

func TestCardOfBag(t *testing.T) {
	p := newPlayerState(vec(0, .3, 0), 0, func() float64 { return 0 })
	if p.Card() != 0 {
		t.Error("empty pockets open doors")
	}
	for _, kind := range []string{"Card2", "Card4", "Card1", "Paper", "PlayingCard"} {
		p.take(newItem(kind, vec(0, 0, 0)))
	}
	if p.Card() != 4 {
		t.Errorf("best card is %d", p.Card())
	}
}

func TestBagHoldsTen(t *testing.T) {
	p := newPlayerState(vec(0, .3, 0), 0, func() float64 { return 0 })
	for range bagSize {
		if !p.take(newItem("Paper", vec(0, 0, 0))) {
			t.Fatal("no room")
		}
	}
	extra := newItem("Card5", vec(0, 0, 0))
	if p.take(extra) || extra.Held || len(p.Bag) != bagSize {
		t.Error("the bag takes more than it holds")
	}
}

func TestDrop(t *testing.T) {
	world := testRoom(t)
	p := newPlayerState(vec(0, .3, 0), 0, func() float64 { return 0 })
	a, b := newItem("Card1", vec(5, 5, 5)), newItem("Paper", vec(5, 5, 5))
	p.take(a)
	p.take(b)
	if !p.drop(world, a) || a.Held || len(p.Bag) != 1 || p.Bag[0] != b {
		t.Fatal("the item is not out of the bag")
	}
	if d := box3d.Length(box3d.Sub(a.Pos, p.Pos)); d > .5 {
		t.Errorf("it lies %v m away", d)
	}
}

func TestEyedropsSlowBlinking(t *testing.T) {
	p := newPlayerState(vec(0, .3, 0), 0, func() float64 { return 0 })
	seconds := func() (n int) {
		for p.Blink.Timer > 0 {
			p.Blink.Update(1, false, false)
			n++
		}
		return n
	}
	plain := seconds()
	drops := newItem("Eyedrops", vec(0, 0, 0))
	p.take(drops)
	if p.useItem(drops) == "" || !drops.Gone || len(p.Bag) != 0 {
		t.Fatal("the drops were not used up")
	}
	if with := seconds(); with < plain*3/2 {
		t.Errorf("eyes open for %d ticks, without drops %d", with, plain)
	}
}

func TestRefined(t *testing.T) {
	for _, c := range []struct {
		kind    string
		setting int
		roll    float64
		want    string
	}{
		{"Card1", 3, .99, "Card2"}, {"Card2", 3, .99, "Card3"}, // no map can be won without these
		{"Card3", 3, .05, "Card4"}, {"Card3", 3, .5, "PlayingCard"}, {"Card4", 3, .5, "Card5"}, {"Card4", 3, .9, "PlayingCard"},
		{"Card5", 3, 0, "PlayingCard"}, {"Card2", 2, 0, "PlayingCard"}, {"Card2", 4, 0, "PlayingCard"}, {"Card5", 0, 0, ""},
		{"Eyedrops", 3, 0, "FineEyedrops"}, {"Eyedrops", 2, 0, "Eyedrops"}, {"Paper", 1, 0, ""}, {"Paper", 4, 0, "Paper"},
	} {
		if got := refined(c.kind, c.setting, c.roll); got != c.want {
			t.Errorf("%s on %s gives %q, not %q", c.kind, refinerSettings[c.setting].name, got, c.want)
		}
	}
}

func TestRefineSwapsItems(t *testing.T) {
	s := &RefinerState{Refiner: Refiner{Setting: 3, Booth: .7}, in: vec(0, 0, 0), out: vec(6, 0, 0), rand: func() float64 { return 0 }}
	card, far, better := newItem("Card1", vec(.2, .1, 0)), newItem("Card1", vec(3, 0, 0)), newItem("Card2", vec(0, 0, 0))
	better.Gone, better.Spare = true, true
	all := []*ItemState{card, far, better}
	s.refine(all)
	if !card.Gone || better.Gone || !s.holds(s.out, better.Pos) {
		t.Errorf("the card did not change: %+v, %+v", card, better)
	}
	if far.Gone || far.Pos != vec(3, 0, 0) {
		t.Error("an item outside changed")
	}
	card.lay(vec(0, 0, 0)) // no spare is left
	s.refine(all)
	if card.Gone || !s.holds(s.out, card.Pos) {
		t.Error("the card is lost")
	}
}
