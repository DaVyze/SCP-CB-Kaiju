package gameplay

import (
	"fmt"

	"kaijuengine.com/engine"
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/matrix"
)

const fpsInterval = 0.5 // seconds per reading

// frameRate averages frames over fpsInterval, so the number stays readable.
type frameRate struct {
	fps     float64
	frame   uint64
	seconds float64
	started bool
}

// sample reports whether fps changed. Its zero value starts a new measurement.
func (r *frameRate) sample(frame uint64, seconds float64) bool {
	if !r.started {
		r.frame, r.seconds, r.started = frame, seconds, true
		return false
	}
	elapsed := seconds - r.seconds
	if elapsed < fpsInterval-1e-9 {
		return false
	}
	r.fps = float64(frame-r.frame) / elapsed
	r.frame, r.seconds = frame, seconds
	return true
}

// FPSCounter shows the frame rate while switched on with the "show_fps" action.
//
//kaiju:component game.FPSCounter
type FPSCounter struct {
	Visible bool `tip:"Show the frame rate from the start."`

	man   *ui.Manager
	box   *ui.Panel
	label *ui.Label
	rate  frameRate
}

func (f *FPSCounter) Start(ctx engine.Context) {
	if ctx.Host.Window == nil {
		return
	}
	f.man = &ui.Manager{}
	f.man.Init(ctx.Host)
	f.box = f.man.Add().ToPanel()
	f.box.Init(nil, ui.ElementTypePanel)
	f.box.DontFitContent()
	f.box.AllowClickThrough()
	f.box.SetColor(matrix.NewColor(0.05, 0.05, 0.05, 1))
	layout := f.box.Base().Layout()
	layout.SetPositioning(ui.PositioningAbsolute)
	layout.SetOffset(12, 10)
	layout.SetZ(10) // above the closed eyes
	layout.Scale(100, 28)
	f.label = f.man.Add().ToLabel()
	f.label.Init("")
	f.label.SetFontSize(20)
	f.label.SetWrap(false)
	f.label.SetMaxWidth(100)
	f.box.AddChild(f.label.Base())
	ctx.Entity.OnDestroy.Add(f.man.Clear)
	f.show(f.Visible)
}

func (f *FPSCounter) show(on bool) {
	f.Visible, f.rate = on, frameRate{}
	if on {
		f.label.SetText("FPS ...")
		f.box.Base().Show()
	} else {
		f.box.Base().Hide()
	}
}

func (f *FPSCounter) LateUpdate(ctx engine.Context, _ matrix.Float) {
	if f.label == nil {
		return
	}
	if ctx.Host.Input.Pressed("show_fps") {
		f.show(!f.Visible)
	}
	if f.Visible && f.rate.sample(uint64(ctx.Host.Frame()), ctx.Host.Runtime()) {
		f.label.SetText(fmt.Sprintf("FPS %.0f", f.rate.fps))
	}
}
