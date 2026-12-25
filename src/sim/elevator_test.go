package sim

import "testing"

func TestElevatorRidesOnlyWithShutDoors(t *testing.T) {
	var e Elevator
	if e.Update(1000, 10, true) || e.At != 0 {
		t.Fatal("moved without a call")
	}
	if !e.Call() || e.Call() {
		t.Fatal("must accept one call at a time")
	}
	if e.Update(1000, 10, false) || e.At != 0 {
		t.Fatal("moved with an open door")
	}
	if e.Update(6, 10, true) || !e.Update(6, 10, true) || e.At != 1 || e.Moving {
		t.Fatalf("did not arrive once: %+v", e)
	}
	e.Call()
	if !e.Update(10, 10, true) || e.At != 0 {
		t.Fatalf("did not ride back: %+v", e)
	}
}
