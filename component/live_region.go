package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// LivePoliteness selects how urgently a LiveRegion announcement should be
// read (Live; the Go framework carries no accessibility
// tree, so it is metadata the owning app can honor).
type LivePoliteness int

// Live region politeness levels.
const (
	// LivePolite waits for the current speech to finish.
	LivePolite LivePoliteness = iota
	// LiveAssertive interrupts current speech; reserve it for urgent status.
	LiveAssertive
)

// LiveRegion is an accessibility live region (the kit live_region): a
// visually-hidden, text-bearing element announcing its text whenever it
// changes, without moving focus or the reader's place.
//
// go-gpui has no accessibility tree to attach the `live` property
// to, so this implementation keeps the rendering contract — the region draws
// its text but takes no space (absolute, zero size, clipped, fully
// transparent) — and exposes the politeness level for callers that route
// announcements themselves (e.g. a platform accessibility bridge).
type LiveRegion struct {
	text       string
	politeness LivePoliteness

	root *elements.Div
}

// NewLiveRegion creates an empty, polite live region.
func NewLiveRegion() *LiveRegion { return &LiveRegion{} }

// SetText replaces the announced text. Empty text announces nothing;
// setting the same text again is silent (screen readers announce changes).
func (l *LiveRegion) SetText(s string) { l.text = s }

// Text returns the currently announced text.
func (l *LiveRegion) Text() string { return l.text }

// Politeness switches between polite (default) and assertive announcing.
func (l *LiveRegion) Politeness(p LivePoliteness) *LiveRegion { l.politeness = p; return l }

// PolitenessLevel reports the current politeness level.
func (l *LiveRegion) PolitenessLevel() LivePoliteness { return l.politeness }

// ElementID implements gpui.Element.
func (l *LiveRegion) ElementID() gpui.ElementId {
	if l.root == nil {
		return gpui.ElementId{}
	}
	return l.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (l *LiveRegion) RequestLayout(w *gpui.Window) { l.root = mountRoot(l.build(w), w) }

// Prepaint implements gpui.Element.
func (l *LiveRegion) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(l.root, w, bounds)
}

// Paint implements gpui.Element.
func (l *LiveRegion) Paint(w *gpui.Window) { l.root.Paint(w) }

func (l *LiveRegion) build(w *gpui.Window) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("live-region", nil))
	st := d.StyleRef()
	st.Absolute()
	st.W(px(0))
	st.H(px(0))
	st.OverflowHidden()
	st.SetOpacity(0)
	d.Child(elements.NewText(l.text))
	return d
}
