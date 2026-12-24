package gameplay

import (
	"fmt"
	"log/slog"
	"math"
	"os/exec"
	"runtime"
	"slices"

	"game/options"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/engine/ui/kui"
	"kaijuengine.com/engine/ui/markup/document"
	"kaijuengine.com/engine_entity_data/content_id"
	"kaijuengine.com/klib"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
)

// repoURL is opened by the menus. Their button stays disabled while it is empty.
const repoURL = "https://github.com/DaVyze/SCP-CB-Kaiju-Edition-"

// Menu shows the start menu, or with Pause set the pause menu on the "pause"
// action. The screens are .kui files, editable in UI Studio.
//
//kaiju:component game.Menu
type Menu struct {
	Pause   bool             `tip:"Wait for the pause key and stop the game while open."`
	Stage   content_id.Stage `tip:"Stage for a new game, or the start screen when Pause is set."`
	Screen  content_id.Kui   `tip:"Main page of this menu."`
	Options content_id.Kui   `tip:"Options page."`

	state *menuState
}

// menuState outlives the component, which Kaiju clears before OnDestroy runs.
type menuState struct {
	Menu
	host   *engine.Host
	man    *ui.Manager
	page   *document.Document
	sub    bool // the options page is open
	closed bool // the stage is gone, late callbacks must do nothing
}

type optionControls struct {
	Vsync      *ui.Checkbox
	Volume     *ui.Slider
	Ray        *ui.Slider
	RayText    *ui.Label
	VolumeText *ui.Label
}

func (c *Menu) Start(ctx engine.Context) {
	if ctx.Host.Window == nil {
		return
	}
	m := &menuState{Menu: *c, host: ctx.Host, man: &ui.Manager{}}
	c.state = m
	m.man.Init(m.host)
	// The game clock stands still while paused, the UI clock does not.
	id := m.host.UIUpdater.AddUpdate(func(float64) {
		if m.page != nil && escapePressed(&m.host.Window.Keyboard) {
			m.later(m.escape)
		}
	})
	ctx.Entity.OnDestroy.Add(func() {
		m.closed = true
		m.host.UIUpdater.RemoveUpdate(&id)
		m.closePage()
		m.man.Clear()
	})
	if !m.Pause {
		m.later(m.open)
	}
}

func (c *Menu) Update(ctx engine.Context, _ matrix.Float) {
	if m := c.state; m != nil && m.Pause && m.page == nil && ctx.Host.Input.Pressed("pause") {
		m.later(m.open)
	}
}

// escapePressed also sees taps that start and end within one frame.
func escapePressed(keys *hid.Keyboard) bool {
	return slices.ContainsFunc(keys.KeyPresses(), func(p hid.KeyPress) bool { return p.Key == hid.KeyboardKeyEscape })
}

// later runs call on the main thread in the next frame.
func (m *menuState) later(call func()) {
	m.host.RunNextFrame(func() {
		if !m.closed {
			call()
		}
	})
}

func (m *menuState) open() {
	releaseMouse(m.host.Window)
	if m.Pause {
		m.host.SetSimulationPaused(true)
	}
	m.show(string(m.Screen), map[string]any{"noRepo": repoURL == ""}, map[string]func(){
		"newGame":  func() { SwitchStage(m.host, string(m.Stage)) },
		"toStart":  func() { SwitchStage(m.host, string(m.Stage)) },
		"resume":   m.resume,
		"options":  m.openOptions,
		"openRepo": func() { openWebsite(repoURL) },
		"quit":     func() { m.host.Close() },
	})
	m.sub = false
}

func (m *menuState) openOptions() {
	var c optionControls
	m.show(string(m.Options), nil, map[string]func(){
		"changed": func() {
			vsync := Settings.VSync
			Settings.VSync, Settings.Volume = c.Vsync.IsChecked(), c.Volume.Value()
			c.VolumeText.SetText(volumeText(Settings.Volume))
			Settings.RayTracing = int(math.Round(float64(c.Ray.Value() * options.MaxRayTracing)))
			c.showRay()
			applyVolume(m.host)
			if Settings.VSync != vsync {
				applyVSync(m.host)
			}
		},
		"back": m.back,
	})
	if m.page == nil {
		return
	}
	var err error
	if c, err = kui.Bind[optionControls](m.page); err != nil {
		slog.Error("options page is incomplete", "error", err)
		return
	}
	m.sub = true
	c.Vsync.SetCheckedWithoutEvent(Settings.VSync)
	c.showRay()
	c.Volume.SetValueWithoutEvent(Settings.Volume)
	c.VolumeText.SetText(volumeText(Settings.Volume))
}

// showRay moves the knob to the exact step and names it.
func (c *optionControls) showRay() {
	c.Ray.SetValueWithoutEvent(float32(Settings.RayTracing) / options.MaxRayTracing)
	c.RayText.SetText(rayText(Settings.RayTracing))
}

func volumeText(v float32) string { return fmt.Sprintf("%.0f %%", v*100) }

func (m *menuState) back() {
	saveSettings()
	m.open()
}

func (m *menuState) escape() {
	switch {
	case m.sub:
		m.back()
	case m.Pause && m.page != nil:
		m.resume()
	}
}

func (m *menuState) resume() {
	m.closePage()
	captureMouse(m.host.Window)
	m.host.SetSimulationPaused(false)
}

func (m *menuState) show(id string, data map[string]any, actions map[string]func()) {
	m.closePage()
	handlers := map[string]func(*document.Element){}
	for name, act := range actions {
		handlers[name] = func(*document.Element) {
			if name == "changed" {
				act()
			} else {
				// The page must not be removed while it handles the click.
				m.later(act)
			}
		}
	}
	page, err := kui.Load(m.man, id, data, handlers)
	if err != nil {
		slog.Error("cannot open menu", "screen", id, "error", err)
		return
	}
	m.page = page
}

func (m *menuState) closePage() {
	if m.page != nil {
		m.page.Destroy()
		m.page = nil
	}
}

func openWebsite(url string) {
	if runtime.GOOS != "linux" {
		go klib.OpenWebsite(url)
		return
	}
	// klib calls "open", which many distributions do not have.
	cmd := exec.Command("xdg-open", url)
	if err := cmd.Start(); err != nil {
		slog.Error("cannot open browser", "error", err)
		return
	}
	go cmd.Wait()
}
