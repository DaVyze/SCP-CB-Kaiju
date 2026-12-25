package gameplay

import "testing"

// The meters sit below the crosshair, centred on every screen size.
func TestMeterRows(t *testing.T) {
	h := BlinkHUD{Width: 200, Height: 14, Position: .7}
	for _, screen := range [][2]float32{{1280, 720}, {1920, 1080}, {3440, 1440}} {
		blink, stamina := h.row(0, screen[0], screen[1]), h.row(1, screen[0], screen[1])
		if left, right := blink.icon.x, screen[0]-(blink.bar.x+blink.bar.w); left-right > .01 || right-left > .01 {
			t.Errorf("%v: %v left, %v right", screen, left, right)
		}
		if blink.bar.y < screen[1]/2 || stamina.bar.y+stamina.bar.h > screen[1]*.8 {
			t.Errorf("%v: rows at %v and %v", screen, blink.bar.y, stamina.bar.y)
		}
		if blink.icon.y+blink.icon.h > stamina.icon.y {
			t.Errorf("%v: the icons overlap", screen)
		}
	}
	if small, big := h.row(0, 1920, 1080), h.row(0, 3840, 2160); big.bar.w != 2*small.bar.w {
		t.Errorf("twice the resolution should give twice the size: %v, %v", small.bar.w, big.bar.w)
	}
}

func TestStaminaFades(t *testing.T) {
	shown := fadeStamina(0, 100, .1)
	if shown != 0 {
		t.Errorf("full stamina should stay hidden: %v", shown)
	}
	for range 20 {
		shown = fadeStamina(shown, 60, .1)
	}
	if shown != 1 {
		t.Errorf("used stamina should show: %v", shown)
	}
	if next := fadeStamina(shown, 100, .1); next >= 1 || next <= 0 {
		t.Errorf("should fade out, not jump: %v", next)
	}
}
