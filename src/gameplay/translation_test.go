package gameplay

import (
	"html"
	"os"
	"regexp"
	"strings"
	"testing"

	"game/locale"
)

// Every visible text needs a translation, so that none is forgotten.
func TestEverythingIsTranslated(t *testing.T) {
	read := func(path string) string {
		data, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	german := []string{lockedText, keycardText, elevatorHereText, elevatorBusyText, seedLetterText, seedLongText, seedEmptyText, "Tor A", "Tor B", pickedText, fullText, dropText, soothedText, cardText, "Lesen", savedText, saveText, notNowText, oldSaveText, neckText, refinedText, shotText, gasText, cellTask, followTask, paperTask, lobbyTask, chamberTask, watchTask, runTask, exitTask, "Benutzen", "Ablegen", "Lizenz: Creative Commons BY-SA 3.0"}
	for _, level := range rayLevels {
		german = append(german, level.name)
	}
	german = append(german, meterPlaces[:]...)
	for _, danger := range dangers {
		german = append(german, danger.name, danger.hint)
	}
	for _, name := range itemNames {
		german = append(german, name)
	}
	text := regexp.MustCompile(`>([^<>{]*\pL[^<>{]*)</(h1|h2|p|label|button)>`)
	for _, page := range []string{"StartMenu", "NewGameMenu", "DeathMenu", "EscapeMenu", "PauseMenu", "Inventory", "Paper", "OptionsMenu"} {
		for _, m := range text.FindAllStringSubmatch(read("Content/UI/"+page+".kui"), -1) {
			german = append(german, html.UnescapeString(m[1]))
		}
	}
	var english []string // headings of the original
	credits := read("CREDITS.txt")
	for _, line := range strings.Split(credits, "\n") {
		if heading, ok := strings.CutPrefix(strings.TrimSpace(line), "*"); ok {
			english = append(english, heading)
		}
	}
	for _, m := range regexp.MustCompile(`<h2[^>]*>([^<]*)</h2>`).FindAllStringSubmatch(read("Content/UI/Credits.kui"), -1) {
		if h := html.UnescapeString(m[1]); !strings.Contains(credits, "*"+h) {
			german = append(german, h)
		}
	}
	if len(german) < 25 || len(english) < 9 {
		t.Fatalf("found only %d and %d texts", len(german), len(english))
	}
	for _, code := range locale.Codes() {
		var need []string
		if code != "de" {
			need = append(need, german...)
		}
		if code != "en" {
			need = append(need, english...)
		}
		for _, s := range need {
			if !locale.Has(code, s) {
				t.Errorf("%s.json has no translation for %q", code, s)
			}
		}
	}
}
