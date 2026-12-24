package sim

import (
	"math"
	"testing"
)

func near(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v ±%v", name, got, want, tol)
	}
}

func zero() float64 { return 0 }

func TestTicksClamped(t *testing.T) {
	near(t, "2 s", Ticks(2), 5, 0)
	near(t, "1/70 s", Ticks(1.0/70), 1, 1e-9)
	near(t, "negative", Ticks(-1), 0, 0)
}

func TestCurveNoOvershoot(t *testing.T) {
	near(t, "step", Curve(1, 0, 10, 1), .1, 1e-9)
	near(t, "up", Curve(1, 0, 1, 5), 1, 0)
	near(t, "down", Curve(0, 1, 1, 5), 0, 0)
}

func TestBlinkInterval(t *testing.T) {
	b, n := NewBlink(zero), 0
	for ; b.Darkness() == 0 && n < 5000; n++ {
		b.Update(1, false, false)
	}
	near(t, "ticks until blink", float64(n), 455/.6, 2)
}

func TestBlinkDuration(t *testing.T) {
	b, n := NewBlink(zero), 0
	b.Update(1, true, true)
	for ; b.Darkness() > 0 && n < 100; n++ {
		b.Update(1, false, false)
	}
	near(t, "ticks closed", float64(n), 20, 1)
	near(t, "fraction after blink", b.Fraction(), 1, .01)
}

func TestBlinkHoldAndRelease(t *testing.T) {
	b, n := NewBlink(zero), 0
	b.Update(1, true, true)
	for i := range 210 {
		b.Update(1, false, true)
		if i > 10 && b.Darkness() != 1 {
			t.Fatalf("eyes open at tick %d: %v", i, b.Darkness())
		}
	}
	for ; b.Darkness() > 0 && n < 100; n++ {
		b.Update(1, false, false)
	}
	near(t, "ticks to reopen", float64(n), 10, 1)
}

func TestSprintDrainsToMinus20(t *testing.T) {
	s := NewStamina()
	for i := 0; s.Value > 0; i++ {
		if i > 2000 {
			t.Fatal("stamina never runs out")
		}
		if !s.Update(1, true, true, false) {
			t.Fatal("not sprinting with stamina left")
		}
	}
	near(t, "exhausted", s.Value, -20, 0)
	if s.Update(1, true, true, false) {
		t.Error("sprinting while exhausted")
	}
}

func TestStaminaRecovers(t *testing.T) {
	s := &Stamina{Value: 50}
	s.Update(1, false, false, false)
	near(t, "standing", s.Value, 50.1875, 1e-9)
	s.Value = 50
	s.Update(1, true, false, false)
	near(t, "walking", s.Value, 50.12, 1e-9)
	s.Value = 99.99
	s.Update(5, false, false, false)
	near(t, "cap", s.Value, 100, 0)
}

func TestNoSprintCrouched(t *testing.T) {
	if NewStamina().Update(1, true, true, true) {
		t.Error("sprinting while crouched")
	}
}

func run(in Input, yaw float64, sprint bool, ticks int) (m Motion, d [3]float64, steps int) {
	for range ticks {
		var step bool
		if d, step = m.Update(1, in, yaw, sprint, true); step {
			steps++
		}
	}
	return m, d, steps
}

func TestWalkSpeedConverges(t *testing.T) {
	m, _, _ := run(Input{Forward: 1}, 0, false, 400)
	near(t, "walk", m.Speed, .018, 1e-6)
	m, _, _ = run(Input{Forward: 1}, 0, true, 400)
	near(t, "sprint", m.Speed, .045, 1e-6)
	m, _, _ = run(Input{Forward: 1, Crouched: true}, 0, false, 400)
	near(t, "crouch", m.Speed, .009, 1e-6)
	near(t, "crouch state", m.Crouch, 1, 1e-6)
}

func TestStops(t *testing.T) {
	m, _, _ := run(Input{Forward: 1}, 0, false, 400)
	m.Update(1, Input{}, 0, false, true)
	near(t, "speed", m.Speed, 0, 0)
}

func TestDiagonalNotFaster(t *testing.T) {
	_, d, _ := run(Input{Forward: 1, Right: 1}, 0, false, 400)
	near(t, "length", math.Hypot(d[0], d[2]), .018, 1e-6)
	if d[0] <= 0 || d[2] >= 0 {
		t.Errorf("direction %v", d)
	}
}

func TestYawTurnsLeft(t *testing.T) {
	_, d, _ := run(Input{Forward: 1}, 0, false, 400)
	near(t, "z at yaw 0", d[2], -.018, 1e-6)
	_, d, _ = run(Input{Forward: 1}, 90, false, 400)
	near(t, "x at yaw 90", d[0], -.018, 1e-6)
}

func TestFalling(t *testing.T) {
	var m Motion
	d, _ := m.Update(1, Input{}, 0, false, false)
	near(t, "first tick", d[1], -.006, 1e-9)
	for range 1000 {
		d, _ = m.Update(1, Input{}, 0, false, false)
	}
	near(t, "terminal", d[1], -2, 1e-9)
	if m.Update(1, Input{}, 0, false, true); m.Drop != 0 {
		t.Errorf("drop %v on ground", m.Drop)
	}
}

func TestStepCadence(t *testing.T) {
	const n = 3600
	_, _, steps := run(Input{Forward: 1}, 0, false, n)
	near(t, "walking steps", float64(steps), n*7.0/360, 1)
	_, _, steps = run(Input{Forward: 1}, 0, true, n)
	near(t, "sprinting steps", float64(steps), n*7*1.5/360, 1)
}

func TestEyeOffset(t *testing.T) {
	m := Motion{}
	near(t, "standing", m.EyeOffset(), .6, 1e-9)
	m.Crouch = 1
	near(t, "crouched", m.EyeOffset(), .3, 1e-9)
	m = Motion{Shake: 90}
	near(t, "bob", m.EyeOffset(), .63, 1e-9)
}
