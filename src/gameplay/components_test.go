package gameplay

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Kaiju ignores components nobody registered, without a word. tools/build.sh
// writes the list.
func TestComponentsAreRegistered(t *testing.T) {
	list, err := os.ReadFile("../entity_data_binding_init.go")
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob("*.go")
	found := 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`(?m)^//kaiju:component (\S+)`).FindAllStringSubmatch(string(data), -1) {
			if found++; !strings.Contains(string(list), `"`+m[1]+`"`) {
				t.Errorf("%s is not registered, run tools/build.sh", m[1])
			}
		}
	}
	if found < 10 {
		t.Errorf("only %d components found", found)
	}
}
