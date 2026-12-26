package gameplay

import (
	"fmt"
	"log/slog"
	"math"
	"slices"

	"game/level"
	"game/locale"
	"game/options"
	"kaijuengine.com/engine"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/engine/ui/kui"
	"kaijuengine.com/engine/ui/markup/document"
	"kaijuengine.com/engine_entity_data/content_id"
	"kaijuengine.com/matrix"
	"kaijuengine.com/platform/hid"
)

// repoURL is opened by the menus. Their button stays disabled while it is empty.
const repoURL = "https://github.com/DaVyze/SCP-CB-Kaiju"

// Menu shows the start menu, or with Pause set the pause menu on the "pause"
// action. The screens are .kui files, editable in UI Studio.
//
//kaiju:component game.Menu
type Menu struct {
	Pause   bool             `tip:"Wait for the pause key and stop the game while open."`
	Stage   content_id.Stage `tip:"Stage for a new game, or the start screen when Pause is set."`
	Screen  content_id.Kui   `tip:"Main page of this menu."`
	Options content_id.Kui   `tip:"Options page."`
	NewGame content_id.Kui   `tip:"Page with the choices for a new game, only for the start menu."`

	Death        content_id.Kui   `tip:"Page after the death of the player, only for the pause menu."`
	Again        content_id.Stage `tip:"Stage for another try after death, only for the pause menu."`
	DeathSeconds float32          `default:"2.5" tip:"Seconds from the death of the player to the page."`

	Escape       content_id.Kui   `tip:"Page after the player escaped, only for the pause menu."`
	Credits      content_id.Kui   `tip:"Credits page."`
	CreditsMusic content_id.Music `tip:"Music while the credits are open."`
	CreditsDelay float32          `default:"10" tip:"Seconds before the credits start to roll."`
	CreditsSpeed float32          `default:"40" tip:"How fast the credits roll, in pixels per second. The mouse wheel works too."`

	state *menuState
}

// menuState outlives the component, which Kaiju clears before OnDestroy runs.
type menuState struct {
	Menu
	host         *engine.Host
	man          *ui.Manager
	page         *document.Document
	leave        func()       // closes the options or credits page, nil on the main page
	roll         *creditsRoll // set while the credits are open
	withoutMouse float32      // seconds the browser has kept the mouse from the running game
	closed       bool         // the stage is gone, late callbacks must do nothing
}

type optionControls struct {
	Vsync          *ui.Checkbox
	Volume         *ui.Slider
	Upscaler       *ui.Checkbox
	Ray            *ui.Slider
	RayText        *ui.Label
	VolumeText     *ui.Label
	Music          *ui.Slider
	MusicText      *ui.Label
	Fullscreen     *ui.Checkbox
	Mouse          *ui.Slider
	MouseText      *ui.Label
	Brightness     *ui.Slider
	BrightnessText *ui.Label
}

func (c *Menu) Start(ctx engine.Context) {
	if ctx.Host.Window == nil {
		return
	}
	m := &menuState{Menu: *c, host: ctx.Host, man: &ui.Manager{}}
	c.state = m
	m.man.Init(m.host)
	// The game clock stands still while paused, the UI clock does not.
	id := m.host.UIUpdater.AddUpdate(func(dt float64) {
		if m.roll != nil {
			// UI updates run side by side. Kaiju loses a scroll that meets its
			// own update of the page, so this waits for the main thread.
			m.later(func() {
				if m.roll != nil {
					m.roll.update(float32(dt))
				}
			})
		}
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

func (c *Menu) Update(ctx engine.Context, dt matrix.Float) {
	m := c.state
	if m == nil || !m.Pause || m.page != nil {
		return
	}
	if player := Active(ctx.Host); player != nil && player.won() {
		m.later(m.openEscape)
		return
	} else if player != nil && player.Dead {
		if player.deadFor > float64(m.DeathSeconds) {
			m.later(m.openDeath)
		}
		return
	}
	if mouseTaken() {
		m.withoutMouse = 0
	} else {
		m.withoutMouse += float32(dt)
	}
	// Without the mouse the menu asks for the click that gives it to the game.
	if ctx.Host.Input.Pressed("pause") || m.withoutMouse > 0.5 {
		m.withoutMouse = 0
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
	m.show(string(m.Screen), map[string]any{"noRepo": repoURL == "", "browser": browser, "game": running.label()}, map[string]func(){
		"newGame":  func() { m.openNewGame(newSeed()) },
		"toStart":  func() { SwitchStage(m.host, string(m.Stage), nil) },
		"resume":   m.resume,
		"options":  m.openOptions,
		"credits":  func() { m.openCredits(m.open) },
		"openRepo": func() { openWebsite(repoURL) },
		"quit":     func() { m.host.Close() },
	})
}

func (m *menuState) openDeath() {
	if m.page != nil {
		return
	}
	releaseMouse(m.host.Window)
	m.host.SetSimulationPaused(true)
	m.show(string(m.Death), map[string]any{"game": running.label()}, map[string]func(){
		"again":   func() { SwitchStage(m.host, string(m.Again), running) },
		"toStart": func() { SwitchStage(m.host, string(m.Stage), nil) },
	})
	m.leave = func() {} // no way back into the game
}

func (m *menuState) openEscape() {
	player := Active(m.host)
	if player == nil {
		return
	}
	releaseMouse(m.host.Window)
	m.host.SetSimulationPaused(true)
	m.show(string(m.Escape), map[string]any{"game": running.label(), "gate": locale.T(player.Escaped()), "time": playTime(player.Played)}, map[string]func(){
		"credits": func() { m.openCredits(m.openEscape) },
		"toStart": func() { SwitchStage(m.host, string(m.Stage), nil) },
	})
	m.leave = func() {} // the game is over
}

type newGameControls struct {
	Seed       *ui.Input
	Danger     *ui.Slider
	DangerText *ui.Label
	DangerHint *ui.Label
	Problem    *ui.Label
}

const (
	seedLetterText = "Bitte nur Ziffern und Buchstaben, ohne U."
	seedLongText   = "Höchstens 12 Zeichen."
	seedEmptyText  = "Bitte einen Seed eingeben oder würfeln."
)

// seedProblem says what is wrong with a seed the player typed.
func seedProblem(err error) string {
	switch err {
	case nil:
		return ""
	case level.ErrSeedEmpty:
		return seedEmptyText
	case level.ErrSeedLong:
		return seedLongText
	}
	return seedLetterText
}

// openNewGame shows the choices for a new game, with a seed ready to start.
func (m *menuState) openNewGame(seed level.Seed) {
	var c newGameControls
	read := func() (level.Seed, error) {
		seed, err := level.ParseSeed(c.Seed.Text())
		problem := seedProblem(err)
		if problem != "" {
			problem = locale.T(problem)
		}
		c.Problem.SetText(problem)
		return seed, err
	}
	showDanger := func() {
		step := dangers[Settings.Danger]
		c.DangerText.SetText(locale.T(step.name))
		c.DangerHint.SetText(locale.T(step.hint))
	}
	leave := func() {
		saveSettings()
		m.open()
	}
	m.show(string(m.NewGame), nil, map[string]func(){
		"changed": func() {
			Settings.Danger = int(math.Round(float64(c.Danger.Value() * options.Normal)))
			showDanger()
			read()
		},
		"reroll": func() {
			c.Seed.SetTextWithoutEvent(level.RandomSeed().String())
			read()
		},
		"start": func() {
			if seed, err := read(); err == nil {
				saveSettings()
				SwitchStage(m.host, string(m.Stage), &Game{Seed: seed, Danger: Settings.Danger})
			}
		},
		"back": leave,
	})
	if m.page == nil {
		return
	}
	var err error
	if c, err = kui.Bind[newGameControls](m.page); err != nil {
		slog.Error("new game page is incomplete", "error", err)
		m.open()
		return
	}
	m.leave = leave
	c.Seed.SetTextWithoutEvent(seed.String())
	c.Danger.SetValueWithoutEvent(float32(Settings.Danger) / options.Normal)
	showDanger()
}

func (m *menuState) openCredits(back func()) {
	stop := playMusic(m.host, track{string(m.CreditsMusic), 1, 0.5, 1})
	leave := func() {
		stop()
		back()
	}
	m.show(string(m.Credits), nil, map[string]func(){"back": leave})
	if m.page == nil {
		leave()
		return
	}
	m.leave = leave
	var err error
	if m.roll, err = newCreditsRoll(m.page, m.CreditsDelay, m.CreditsSpeed); err != nil {
		slog.Error("credits page is incomplete", "error", err)
	}
}

func (m *menuState) openOptions() {
	var c optionControls
	m.show(string(m.Options), map[string]any{"languageName": locale.Name(Language()), "metersPlace": locale.T(meterPlaces[Settings.Meters]), "browser": browser, "desktop": !browser}, map[string]func(){
		"changed": func() {
			vsync := Settings.VSync
			Settings.VSync, Settings.Volume = c.Vsync.IsChecked(), c.Volume.Value()
			c.VolumeText.SetText(percent(Settings.Volume))
			Settings.Music = c.Music.Value()
			c.MusicText.SetText(percent(Settings.Music))
			Settings.RayTracing = int(math.Round(float64(c.Ray.Value() * options.MaxRayTracing)))
			c.showRay()
			applyVolume(m.host)
			if on := c.Upscaler.IsChecked(); on != Settings.Upscaler {
				Settings.Upscaler = on
				applyRenderScale(m.host)
			}
			Settings.Mouse = sliderFactor(c.Mouse.Value(), options.MaxMouse)
			c.MouseText.SetText(percent(Settings.Mouse))
			Settings.Brightness = sliderFactor(c.Brightness.Value(), options.MaxBrightness)
			c.BrightnessText.SetText(percent(Settings.Brightness))
			Settings.Fullscreen = c.Fullscreen.IsChecked()
			m.later(func() {
				applyBrightness(m.host)
				applyFullscreen(m.host)
			})
			if Settings.VSync != vsync {
				applyVSync(m.host)
			}
		},
		"meters": func() {
			Settings.Meters = (Settings.Meters + 1) % len(meterPlaces)
			m.openOptions() // again, with the new place
		},
		"language": func() {
			Settings.Language = locale.Next(Language())
			locale.Use(Settings.Language)
			m.openOptions() // again, in the new language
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
	m.leave = m.back
	c.Vsync.SetCheckedWithoutEvent(Settings.VSync)
	c.Upscaler.SetCheckedWithoutEvent(Settings.Upscaler)
	c.showRay()
	c.Volume.SetValueWithoutEvent(Settings.Volume)
	c.VolumeText.SetText(percent(Settings.Volume))
	c.Music.SetValueWithoutEvent(Settings.Music)
	c.MusicText.SetText(percent(Settings.Music))
	c.Fullscreen.SetCheckedWithoutEvent(Settings.Fullscreen)
	c.Mouse.SetValueWithoutEvent(factorSlider(Settings.Mouse, options.MaxMouse))
	c.MouseText.SetText(percent(Settings.Mouse))
	c.Brightness.SetValueWithoutEvent(factorSlider(Settings.Brightness, options.MaxBrightness))
	c.BrightnessText.SetText(percent(Settings.Brightness))
}

// showRay moves the knob to the exact step and names it.
func (c *optionControls) showRay() {
	c.Ray.SetValueWithoutEvent(float32(Settings.RayTracing) / options.MaxRayTracing)
	c.RayText.SetText(locale.T(rayText(Settings.RayTracing)))
}

func percent(v float32) string { return fmt.Sprintf("%.0f %%", v*100) }

func (m *menuState) back() {
	saveSettings()
	m.open()
}

func (m *menuState) escape() {
	switch {
	case m.leave != nil:
		m.leave()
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
	for _, e := range page.Elements {
		if label := e.InnerLabel(); label != nil {
			if text := label.Text(); locale.T(text) != text {
				label.SetText(locale.T(text))
			}
		}
	}
	m.page = page
}

func (m *menuState) closePage() {
	m.leave, m.roll = nil, nil
	if m.page != nil {
		m.page.Destroy()
		m.page = nil
	}
}
