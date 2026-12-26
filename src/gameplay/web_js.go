package gameplay

import (
	"errors"
	"syscall/js"

	"game/options"
)

// browser is true in the web version. The browser sets the pace of the
// pictures, has no ray tracing and closes the game with its tab.
const browser = true

const (
	optionsKey = "scpcb.options"
	saveKey    = "scpcb.save"
)

// Ctrl crouches and W walks, but together they close the tab. So the browser
// asks before it does that while the game has the mouse.
func init() {
	js.Global().Call("addEventListener", "beforeunload", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if mouseTaken() {
			args[0].Call("preventDefault")
		}
		return nil
	}))
}

// The browser forbids the storage in some private windows with an exception.
func storage(use func(js.Value)) (err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("the browser does not allow to store anything")
		}
	}()
	use(js.Global().Get("localStorage"))
	return nil
}

func loadOptions() options.Options {
	o := options.Defaults
	storage(func(s js.Value) {
		if text := s.Call("getItem", optionsKey); text.Type() == js.TypeString {
			o = options.Parse([]byte(text.String()))
		}
	})
	return o
}

func storeOptions(o options.Options) error {
	data, err := o.Encode()
	if err != nil {
		return err
	}
	return storage(func(s js.Value) { s.Call("setItem", optionsKey, string(data)) })
}

func loadSave() (data []byte, err error) {
	err = storage(func(s js.Value) {
		if text := s.Call("getItem", saveKey); text.Type() == js.TypeString {
			data = []byte(text.String())
		}
	})
	return data, err
}

func storeSave(data []byte) error {
	return storage(func(s js.Value) { s.Call("setItem", saveKey, string(data)) })
}

// mouseTaken reports whether the browser really gives the mouse to the game.
// It does so only after a click, and Escape takes the mouse back without
// telling Kaiju.
func mouseTaken() bool { return js.Global().Get("document").Get("pointerLockElement").Truthy() }

func openWebsite(url string) { js.Global().Call("open", url, "_blank", "noopener") }
