// Package locale translates the texts of the game. Each language is a JSON
// file next to this one that maps the text in the pages and the code to its
// translation. The menus are written in German, the original credits in
// English. A new file is a new language.
package locale

import (
	"embed"
	"encoding/json"
	"slices"
	"strings"
	"sync/atomic"
)

type language struct {
	Name  string            `json:"name"` // in the language itself
	Texts map[string]string `json:"texts"`
}

// fallback is for players whose language has no translation.
const fallback = "en"

//go:embed *.json
var files embed.FS

var languages = load()

var current atomic.Pointer[language]

func load() map[string]*language {
	entries, err := files.ReadDir(".")
	if err != nil {
		panic(err)
	}
	all := map[string]*language{}
	for _, e := range entries {
		data, err := files.ReadFile(e.Name())
		if err != nil {
			panic(err)
		}
		l := &language{}
		if err := json.Unmarshal(data, l); err != nil {
			panic(e.Name() + ": " + err.Error())
		}
		all[strings.TrimSuffix(e.Name(), ".json")] = l
	}
	return all
}

// Codes lists the languages, for example "de".
func Codes() []string {
	codes := make([]string, 0, len(languages))
	for code := range languages {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	return codes
}

// Name gives the language's own name for itself.
func Name(code string) string {
	if l := languages[code]; l != nil {
		return l.Name
	}
	return ""
}

// Next gives the language after code, the first one after the last.
func Next(code string) string {
	codes := Codes()
	return codes[(slices.Index(codes, code)+1)%len(codes)]
}

// Pick chooses the language from the option of the player, which may be empty,
// and the language tag of the system.
func Pick(option, system string) string {
	base, _, _ := strings.Cut(system, "-")
	for _, code := range []string{option, system, base} {
		if languages[code] != nil {
			return code
		}
	}
	return fallback
}

// Use switches to a language of Codes.
func Use(code string) { current.Store(languages[code]) }

// Has reports whether a language translates the text.
func Has(code, text string) bool {
	l := languages[code]
	return l != nil && l.Texts[text] != ""
}

// T translates a text. Texts without a translation, like names, stay.
func T(text string) string {
	if l := current.Load(); l != nil {
		if s := l.Texts[text]; s != "" {
			return s
		}
	}
	return text
}
