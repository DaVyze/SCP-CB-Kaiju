package level

import "testing"

func TestSeedText(t *testing.T) {
	for text, want := range map[string]string{
		"K7M2-9QXD-4T1B":   "K7M2-9QXD-4T1B",
		"k7m29qxd4t1b":     "K7M2-9QXD-4T1B",
		" k7m2 9qxd 4tlb ": "K7M2-9QXD-4T1B",
		"oOiIlL":           "0000-0000-1111",
		"7":                "0000-0000-0007",
		"ZZZZZZZZZZZZ":     "ZZZZ-ZZZZ-ZZZZ",
	} {
		s, err := ParseSeed(text)
		if err != nil || s.String() != want {
			t.Errorf("ParseSeed(%q) = %v, %v, want %v", text, s, err, want)
		}
	}
	for _, text := range []string{"", " - ", "U", "K7M2-9QXD-4T1BX", "ä", "?"} {
		if s, err := ParseSeed(text); err == nil {
			t.Errorf("ParseSeed(%q) = %v, want an error", text, s)
		}
	}
	for range 100 {
		s := RandomSeed()
		if back, err := ParseSeed(s.String()); err != nil || back != s {
			t.Errorf("%v comes back as %v, %v", s, back, err)
		}
	}
	if RandomSeed() == RandomSeed() {
		t.Error("two random seeds are the same")
	}
}
