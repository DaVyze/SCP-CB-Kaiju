package sim

import (
	"math"
	"testing"
)

func TestDoorOpensLikeTheOriginal(t *testing.T) {
	d := NewDoor(false)
	if d.Moving() || d.Fraction() != 0 {
		t.Fatalf("closed door: %+v", d)
	}
	// The original adds sin(state)/80 per tick while state runs from 0 to 180.
	state, want := 0.0, 0.0
	d.Open = true
	for tick := 1; tick <= 90; tick++ {
		state += 2
		want += sinDeg(state) / 80
		d.Update(1, 90)
		if got := d.Fraction() * DoorTravel; math.Abs(got-want) > .015 {
			t.Fatalf("tick %d: %v, want %v", tick, got, want)
		}
		if d.Moving() != (tick < 90) {
			t.Fatalf("tick %d: moving %v", tick, d.Moving())
		}
	}
	if d.Fraction() != 1 {
		t.Errorf("end at %v", d.Fraction())
	}
}

func TestDoorCloses(t *testing.T) {
	d := NewDoor(true)
	if d.Moving() || d.Fraction() != 1 {
		t.Fatalf("open door: %+v", d)
	}
	d.Open = false
	d.Update(45, 90)
	if math.Abs(d.Fraction()-.5) > 1e-9 || !d.Moving() {
		t.Errorf("half way: %v", d.Fraction())
	}
	d.Update(500, 90)
	if d.Fraction() != 0 || d.Moving() {
		t.Errorf("end at %v", d.Fraction())
	}
}

func TestDoorWithoutDurationJumps(t *testing.T) {
	d := NewDoor(false)
	d.Open = true
	d.Update(1, 0)
	if d.Fraction() != 1 || d.Moving() {
		t.Errorf("%v", d.Fraction())
	}
}

func TestDoorShutsAfterAWhile(t *testing.T) {
	d := NewDoor(false)
	d.Hold = 350
	d.Open = true
	warned, shut := 0, 0
	for tick := 1; tick <= 1000; tick++ {
		wasOpen := d.Open
		if d.Update(1, 90) {
			warned = tick
		}
		if wasOpen && !d.Open {
			shut = tick
		}
	}
	// 90 ticks to open, then 350, with the siren 110 ticks before the end.
	if warned != 330 || shut != 440 {
		t.Errorf("warned at %d, shut at %d", warned, shut)
	}
	d.Open = true
	for range 200 {
		d.Update(1, 90)
	}
	if !d.Open {
		t.Error("the time must start anew each time")
	}
}

func TestDoorStaysOpenWithoutTime(t *testing.T) {
	d := NewDoor(true)
	for range 5000 {
		if d.Update(1, 90) || !d.Open {
			t.Fatal("closed by itself")
		}
	}
}
