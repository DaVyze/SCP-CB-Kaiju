package gameplay

import (
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/engine/ui/kui"
	"kaijuengine.com/engine/ui/markup/document"
)

// creditsRoll moves the text of the open credits page and keeps the heading
// of the current part below the title once it has rolled out of view.
type creditsRoll struct {
	wait, speed float32
	panel       *ui.Panel
	section     *ui.Label
	headings    []*ui.UI
	names       []string
}

type creditsControls struct {
	Roll    *ui.Panel
	Section *ui.Label
}

func newCreditsRoll(page *document.Document, wait, speed float32) (*creditsRoll, error) {
	c, err := kui.Bind[creditsControls](page)
	if err != nil {
		return nil, err
	}
	r := &creditsRoll{wait: wait, speed: speed, panel: c.Roll, section: c.Section}
	for _, h := range page.GetElementsByTagName("h2") {
		if text := h.InnerLabel(); text != nil {
			r.headings = append(r.headings, h.UI)
			r.names = append(r.names, text.Text())
		}
	}
	return r, nil
}

func (r *creditsRoll) update(dt float32) {
	if d := r.advance(dt); d > 0 {
		r.panel.SetScrollY(r.panel.ScrollY() + d)
	}
	top := edgeHeight(r.panel.Base(), 0.5)
	below := make([]float32, len(r.headings))
	for i, h := range r.headings {
		below[i] = top - edgeHeight(h, -0.5)
	}
	if name := creditsSection(r.names, below); name != r.section.Text() {
		r.section.SetText(name)
	}
}

// edgeHeight gives the height of a point on the element, 0.5 is its upper edge.
func edgeHeight(e *ui.UI, part float32) float32 {
	return float32(e.Entity().Transform.WorldPosition().Y()) + part*float32(e.Layout().PixelSize().Y())
}

// advance gives the pixels to roll after dt more seconds.
func (r *creditsRoll) advance(dt float32) float32 {
	rolling := max(dt-r.wait, 0)
	r.wait = max(r.wait-dt, 0)
	return rolling * r.speed
}

// creditsSection names the last heading that ends above the top edge.
func creditsSection(names []string, below []float32) string {
	name := ""
	for i, b := range below {
		if b <= 0 {
			name = names[i]
		}
	}
	return name
}
