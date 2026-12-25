package locale

import "testing"

func TestPick(t *testing.T) {
	for _, c := range []struct{ option, system, want string }{
		{"", "de-DE", "de"}, {"", "de", "de"}, {"", "en-US", "en"},
		{"", "fr-CA", "en"},   // no such translation yet
		{"de", "en-US", "de"}, // the option wins
		{"xx", "de-AT", "de"}, // a translation that is gone
	} {
		if got := Pick(c.option, c.system); got != c.want {
			t.Errorf("option %q on %q: %q, want %q", c.option, c.system, got, c.want)
		}
	}
}

func TestTranslate(t *testing.T) {
	defer Use("de")
	Use("en")
	if got := T("Optionen"); got != "Options" {
		t.Errorf("got %q", got)
	}
	if got := T("Regalis"); got != "Regalis" {
		t.Errorf("texts without a translation should stay: %q", got)
	}
	Use("de")
	if got := T("Optionen"); got != "Optionen" {
		t.Errorf("got %q", got)
	}
	if got := T("Programmers"); got != "Programmierung" {
		t.Errorf("got %q", got)
	}
}

func TestNextGoesThroughAllLanguages(t *testing.T) {
	seen := map[string]bool{}
	code := "de"
	for range Codes() {
		if seen[code] || Name(code) == "" {
			t.Errorf("%q comes twice or has no name", code)
		}
		seen[code] = true
		code = Next(code)
	}
	if code != "de" {
		t.Errorf("should be back at the start, not at %q", code)
	}
}
