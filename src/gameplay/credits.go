package gameplay

import (
	"errors"
	"fmt"

	"kaijuengine.com/engine/ui"
	"kaijuengine.com/engine/ui/kui"
	"kaijuengine.com/engine/ui/markup/document"
)

// creditsRoll moves the text of the open credits page. The heading of the
// current part stays at the top until the next one rolls over it.
type creditsRoll struct {
	wait, speed float32
	panel       *ui.Panel
	page        *document.Document
	pin         *document.Element // covers the top of the roll with a copy of the heading
	pinText     *ui.Label
	pinHeight   float32
	visible     float32
	current     int
	headings    []*ui.UI
	names       []string
}

type creditsControls struct {
	Roll    *ui.Panel
	PinText *ui.Label
}

func newCreditsRoll(page *document.Document, wait, speed float32) (*creditsRoll, error) {
	c, err := kui.Bind[creditsControls](page)
	if err != nil {
		return nil, err
	}
	pins := page.GetElementsByClass("pin")
	if len(pins) != 1 {
		return nil, errors.New("no element of class pin")
	}
	r := &creditsRoll{wait: wait, speed: speed, panel: c.Roll, page: page, pin: pins[0], pinText: c.PinText, current: -1}
	for _, h := range page.GetElementsByTagName("h2") {
		if text := h.InnerLabel(); text != nil {
			r.headings = append(r.headings, h.UI)
			r.names = append(r.names, text.Text())
		}
	}
	return r, nil
}

func (r *creditsRoll) update(dt float32) {
	if r.pinHeight == 0 {
		r.pinHeight = float32(r.pin.UI.Layout().PixelSize().Y())
	}
	d := r.advance(dt)
	if d > 0 {
		r.panel.SetScrollY(r.panel.ScrollY() + d)
	}
	top := upperEdge(r.panel.Base())
	below := make([]float32, len(r.headings))
	for i, h := range r.headings {
		below[i] = top - upperEdge(h)
	}
	current, visible := pinnedHeading(below, r.pinHeight)
	if current != r.current && current >= 0 {
		r.pinText.SetText(r.names[current])
	}
	r.current = current
	if visible != r.visible {
		// The style of the page would undo a change of the layout alone.
		r.page.SetElementStyleProperty(r.pin, "height", fmt.Sprintf("%.2fpx", visible))
		r.visible = visible
	}
}

func upperEdge(e *ui.UI) float32 {
	return float32(e.Entity().Transform.WorldPosition().Y() + e.Layout().PixelSize().Y()/2)
}

// advance gives the pixels to roll after dt more seconds.
func (r *creditsRoll) advance(dt float32) float32 {
	rolling := max(dt-r.wait, 0)
	r.wait = max(r.wait-dt, 0)
	return rolling * r.speed
}

// pinnedHeading finds the last heading that has reached the top, or -1. The
// visible part of it shrinks while the next one rolls over it.
func pinnedHeading(below []float32, height float32) (current int, visible float32) {
	current = -1
	for i, b := range below {
		if b > 0.5 { // positions are not exact to the pixel
			if current >= 0 {
				return current, min(height, b)
			}
			return current, 0
		}
		current = i
	}
	return current, height
}
