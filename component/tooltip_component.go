package component

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// tooltipLastVisibleMS records (wall-clock) when any kit tooltip was last
// visible, for the grace-period fast switch: hovering a new trigger while
// a tooltip was recently up shows immediately instead of waiting out the
// full show delay.
var tooltipLastVisibleMS atomic.Int64

// tooltipPersist is the transient hover state, persisted in a package
// registry keyed by anchor id so tooltips survive the per-frame rebuilds
// of components that recreate their Tooltip (or Button) instances every
// render. (Framework element-state keys differ between build and event
// dispatch contexts, which made direct UseElementState persistence lose
// hover transitions.)
type tooltipPersist struct {
	hoverOpen   bool
	hoverState  bool
	panelHover  bool
	dismissed   bool
	pendingOpen int64
	pendingHide int64
	shown       bool
	enterEpoch  int
	shownAtMS   int64
	// Last painted geometry, so placement survives per-frame rebuilds.
	tbX, tbY, tbW, tbH float32
	pw, ph             float32
}

var (
	tooltipPersistMu  sync.Mutex
	tooltipPersistMap = map[string]*tooltipPersist{}
)

func (t *Tooltip) loadPersist(w *gpui.Window) {
	tooltipPersistMu.Lock()
	defer tooltipPersistMu.Unlock()
	s, ok := tooltipPersistMap[t.anchorID]
	if !ok {
		return
	}
	t.hoverOpen = s.hoverOpen
	t.hoverState = s.hoverState
	t.panelHover = s.panelHover
	t.dismissed = s.dismissed
	t.pendingOpen = s.pendingOpen
	t.pendingHide = s.pendingHide
	t.shown = s.shown
	t.enterEpoch = s.enterEpoch
	t.shownAtMS = s.shownAtMS
	if s.tbW > 0 || s.tbH > 0 {
		t.triggerBounds = geometry.Bounds[geometry.Pixels]{
			Origin: geometry.PointPixels(s.tbX, s.tbY),
			Size:   geometry.SizePixels(s.tbW, s.tbH),
		}
	}
	if s.pw > 0 || s.ph > 0 {
		t.panelSize = geometry.SizePixels(s.pw, s.ph)
	}
}

func (t *Tooltip) savePersist(w *gpui.Window) {
	tooltipPersistMu.Lock()
	defer tooltipPersistMu.Unlock()
	if len(tooltipPersistMap) > 512 {
		tooltipPersistMap = map[string]*tooltipPersist{}
	}
	tooltipPersistMap[t.anchorID] = &tooltipPersist{
		hoverOpen:   t.hoverOpen,
		hoverState:  t.hoverState,
		panelHover:  t.panelHover,
		dismissed:   t.dismissed,
		pendingOpen: t.pendingOpen,
		pendingHide: t.pendingHide,
		shown:       t.shown,
		enterEpoch:  t.enterEpoch,
		shownAtMS:   t.shownAtMS,
		tbX:         t.triggerBounds.Origin.X.AsF32(),
		tbY:         t.triggerBounds.Origin.Y.AsF32(),
		tbW:         t.triggerBounds.Size.Width.AsF32(),
		tbH:         t.triggerBounds.Size.Height.AsF32(),
		pw:          t.panelSize.Width.AsF32(),
		ph:          t.panelSize.Height.AsF32(),
	}
}

const tooltipGraceMS = int64(300)

// Tooltip is the styled-component tooltip (the kit tooltip): a small
// popover surface that appears while the trigger is hovered. Placement is
// side-based with the same flipping as the upstream positioner: when the
// preferred side does not fit in the window, the tooltip flips to the
// opposite side preserving the gap, then clamps to a 4px window margin.
// The plain Div.Tooltip text helper stays untouched; this type supports
// rich content, explicit placement, delays and a keybinding chip.
type Tooltip struct {
	trigger      gpui.Element
	content      gpui.Element
	text         string
	keyBinding   string
	maxWidth     float32
	placement    string // "bottom" (default) | "top" | "left" | "right"
	offset       float32
	open         bool
	controlled   bool
	hoverOpen    bool // non-controlled hover state of the trigger
	hoverState   bool // last known pointer-over-trigger, for paint-time sampling
	panelHover   bool // pointer rests on the tooltip surface itself
	dismissed    bool // pressed while open: stays hidden until the pointer leaves
	openDelayMS  int64
	hideDelayMS  int64
	pendingOpen  int64
	pendingHide  int64
	shown        bool
	enterEpoch   int
	shownAtMS    int64
	onOpenChange func(open bool, w *gpui.Window)
	anchorID     string

	// Geometry captured at paint time for Attach placement.
	triggerBounds geometry.Bounds[geometry.Pixels]
	panelSize     geometry.Size[geometry.Pixels]
	wrapEl        *elements.Div
	panelEl       *elements.Div
	panelAnchored *elements.Anchored
	gate          *tooltipGate

	root *elements.Div
}

// tooltipGate is a window-deferred draw entry: the window paints it after
// the main tree (between paint phases), so the tooltip panel lands on top
// of later siblings. The panel also paints once in-tree (for layout,
// prepaint and hitboxes); the gate repaints it in the deferred phase.
type tooltipGate struct {
	panel gpui.Element
}

func (g *tooltipGate) ElementID() gpui.ElementId { return gpui.ElementId{} }

func (g *tooltipGate) RequestLayout(w *gpui.Window) {}

func (g *tooltipGate) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {}

func (g *tooltipGate) Paint(w *gpui.Window) {
	if g.panel != nil {
		w.PaintElement(g.panel)
	}
}

// NewTooltip creates a rich-content tooltip: content floats on the given
// trigger while it is hovered.
func NewTooltip(trigger, content gpui.Element) *Tooltip {
	return &Tooltip{
		trigger:     trigger,
		content:     content,
		placement:   "bottom",
		offset:      0,
		openDelayMS: 500,
		hideDelayMS: 300,
		anchorID:    ovlNextAnchorID("tooltip"),
	}
}

// NewTooltipText creates a plain-text tooltip around the given trigger.
func NewTooltipText(trigger gpui.Element, text string) *Tooltip {
	return &Tooltip{
		trigger:     trigger,
		text:        text,
		placement:   "bottom",
		offset:      0,
		openDelayMS: 500,
		hideDelayMS: 300,
		anchorID:    ovlNextAnchorID("tooltip"),
	}
}

// Placement sets the side of the trigger the tooltip appears on: "bottom"
// (default), "top", "left" or "right". Top/bottom center the tooltip
// horizontally on the trigger; left/right center it vertically. When the
// preferred side does not fit in the window, the tooltip flips to the
// opposite side with the same gap.
func (t *Tooltip) Placement(s string) *Tooltip { t.placement = s; return t }

// Offset sets the gap between trigger and tooltip (default 0; the surface
// itself carries a 12px inset from the popup bounds).
func (t *Tooltip) Offset(v float32) *Tooltip { t.offset = v; return t }

// KeyBinding shows a keyboard shortcut chip at the tooltip's right edge.
func (t *Tooltip) KeyBinding(label string) *Tooltip { t.keyBinding = label; return t }

// MaxWidth caps the width of the tooltip surface in logical pixels (0 =
// unbounded); long text wraps within it.
func (t *Tooltip) MaxWidth(v float32) *Tooltip { t.maxWidth = v; return t }

// OpenDelayMS delays showing the tooltip after the trigger is hovered
// (default 500).
func (t *Tooltip) OpenDelayMS(ms int64) *Tooltip {
	if ms < 0 {
		ms = 0
	}
	t.openDelayMS = ms
	return t
}

// HideDelayMS sets how long the tooltip stays after the pointer leaves
// the trigger (the grace period, default 300). Hovering another trigger
// during the grace period switches immediately.
func (t *Tooltip) HideDelayMS(ms int64) *Tooltip {
	if ms < 0 {
		ms = 0
	}
	t.hideDelayMS = ms
	return t
}

// Open pins the tooltip open/closed (controlled mode: hover no longer
// changes the visibility, it is reported through OnOpenChange instead).
func (t *Tooltip) Open(v bool) *Tooltip { t.open = v; t.controlled = true; return t }

// IsOpen reports whether the tooltip is currently visible.
func (t *Tooltip) IsOpen() bool {
	if t.controlled {
		return t.open
	}
	return t.hoverOpen || t.panelHover
}

// SetOpen overrides the controlled open state.
func (t *Tooltip) SetOpen(v bool) { t.open = v; t.controlled = true }

// OnOpenChange registers the open-state change handler.
func (t *Tooltip) OnOpenChange(f func(open bool, w *gpui.Window)) *Tooltip {
	t.onOpenChange = f
	return t
}

// ElementID implements gpui.Element.
func (t *Tooltip) ElementID() gpui.ElementId {
	if t.root == nil {
		return gpui.ElementId{}
	}
	return t.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (t *Tooltip) RequestLayout(w *gpui.Window) { t.root = mountRoot(t.build(w), w) }

// Prepaint implements gpui.Element.
func (t *Tooltip) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(t.root, w, bounds)
	if t.panelAnchored != nil && t.IsOpen() {
		if t.gate == nil {
			t.gate = &tooltipGate{}
		}
		t.gate.panel = t.panelAnchored
		w.DeferDraw(t.gate, w.ElementOffset(), 100)
	}
}

// Paint implements gpui.Element.
func (t *Tooltip) Paint(w *gpui.Window) {
	t.root.Paint(w)
	if t.wrapEl != nil {
		if b := w.ElementBounds(t.wrapEl); b.Size.Width.AsF32() > 0 || b.Size.Height.AsF32() > 0 {
			t.triggerBounds = b
		}
	}
	if t.panelEl != nil {
		if b := w.ElementBounds(t.panelEl); b.Size.Width.AsF32() > 0 {
			t.panelSize = b.Size
		}
	}
	if t.IsOpen() {
		tooltipLastVisibleMS.Store(time.Now().UnixMilli())
	}
	t.savePersist(w)
}

func (t *Tooltip) build(w *gpui.Window) *elements.Div {
	t.loadPersist(w)
	t.sampleHover(w)
	t.resolvePending(w)
	if t.IsOpen() {
		if !t.shown {
			t.shown = true
			t.enterEpoch++
			t.shownAtMS = w.NowMilliseconds()
		}
		tooltipLastVisibleMS.Store(time.Now().UnixMilli())
		// Keep frames flowing until the enter animation completes, so
		// the panel settles without waiting for input.
		if w.NowMilliseconds()-t.shownAtMS < 150 {
			ovlScheduleRefresh(w, 16*time.Millisecond)
		}
	} else {
		t.shown = false
	}
	placement := sanitizePlacement(t.placement)
	root := elements.NewDiv()
	root.ID(idFor("tooltip-component", t.anchorID))
	st := root.StyleRef()
	st.Flex()

	wrap := elements.NewDiv()
	wrap.ID(idFor("tooltip-trigger", t.anchorID))
	wst := wrap.StyleRef()
	wst.Relative()
	wst.Flex()
	t.wrapEl = wrap
	if t.trigger != nil {
		wrap.Child(t.trigger)
	}
	wrap.OnHover(func(hovered bool, w *gpui.Window) {
		t.onHover(hovered, w)
	})
	wrap.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
		if ev.Button != platform.ButtonLeft {
			return
		}
		// A press dismisses the tooltip until the pointer leaves the
		// trigger (the press itself still activates the trigger).
		if !t.controlled && t.IsOpen() {
			t.dismissed = true
			t.hoverOpen = false
			t.panelHover = false
			t.pendingOpen = 0
			t.pendingHide = 0
			t.savePersist(w)
			w.Refresh()
		}
	})
	root.Child(wrap)
	t.panelAnchored = nil
	if t.IsOpen() {
		t.panelAnchored = t.buildPanel(w, placement)
		root.Child(t.panelAnchored)
	}
	t.savePersist(w)
	return root
}

// sampleHover reconciles hover state with the tracked mouse position at
// build time, so a trigger that appears (or moves) under a stationary
// cursor shows its tooltip without requiring a mouse move first.
func (t *Tooltip) sampleHover(w *gpui.Window) {
	if t.triggerBounds.Size.Width.AsF32() <= 0 && t.triggerBounds.Size.Height.AsF32() <= 0 {
		return
	}
	hovered := !w.LastInputWasKeyboard() && geometry.BoundsContains(t.triggerBounds, w.MousePosition())
	if hovered != t.hoverState {
		t.hoverState = hovered
		t.transitionHover(hovered, w)
	}
}

// resolvePending applies elapsed hover delays.
func (t *Tooltip) resolvePending(w *gpui.Window) {
	if t.controlled {
		return
	}
	now := w.NowMilliseconds()
	if !t.hoverOpen && t.pendingOpen > 0 && now >= t.pendingOpen {
		t.hoverOpen = true
		t.pendingOpen = 0
	}
	if t.hoverOpen && t.pendingHide > 0 && now >= t.pendingHide && !t.panelHover {
		t.hoverOpen = false
		t.pendingHide = 0
	}
}

// graceActive reports whether any kit tooltip was visible within the
// grace period, making a new hover show immediately.
func (t *Tooltip) graceActive() bool {
	last := tooltipLastVisibleMS.Load()
	return last > 0 && time.Now().UnixMilli()-last < tooltipGraceMS
}

// onHover handles a trigger hover transition from pointer events.
func (t *Tooltip) onHover(hovered bool, w *gpui.Window) {
	t.hoverState = hovered
	t.transitionHover(hovered, w)
	if !t.controlled {
		t.savePersist(w)
		w.Refresh()
	}
}

// transitionHover applies a hover transition without refreshing or
// persisting; paint-time sampling uses it directly.
func (t *Tooltip) transitionHover(hovered bool, w *gpui.Window) {
	if t.controlled {
		if t.onOpenChange != nil {
			t.onOpenChange(hovered, w)
		}
		return
	}
	now := w.NowMilliseconds()
	if hovered {
		if t.dismissed {
			return
		}
		t.pendingHide = 0
		if !t.hoverOpen {
			if t.openDelayMS <= 0 || t.graceActive() {
				t.hoverOpen = true
				t.pendingOpen = 0
			} else {
				t.pendingOpen = now + t.openDelayMS
				ovlScheduleRefresh(w, time.Duration(t.openDelayMS)*time.Millisecond)
			}
		}
	} else {
		t.dismissed = false
		t.pendingOpen = 0
		if t.hoverOpen {
			if t.hideDelayMS > 0 {
				t.pendingHide = now + t.hideDelayMS
				ovlScheduleRefresh(w, time.Duration(t.hideDelayMS)*time.Millisecond)
			} else if !t.panelHover {
				t.hoverOpen = false
				t.panelHover = false
			}
		}
	}
	if t.onOpenChange != nil {
		t.onOpenChange(hovered, w)
	}
}

// resolvePlacement picks the side to place on, mirroring the upstream
// positioner: keep the preferred side when the popup fits there, flip to
// the opposite side when it fits there, otherwise take the side with
// more available space. available_* are measured against the window
// shrunk by the 4px margin.
func resolveSide(preferred string, trigger geometry.Bounds[geometry.Pixels], popupW, popupH float32, winW, winH float32) string {
	const margin = float32(4)
	availLeft := trigger.Origin.X.AsF32() - margin
	if availLeft < 0 {
		availLeft = 0
	}
	availRight := winW - margin - (trigger.Origin.X.AsF32() + trigger.Size.Width.AsF32())
	if availRight < 0 {
		availRight = 0
	}
	availAbove := trigger.Origin.Y.AsF32() - margin
	if availAbove < 0 {
		availAbove = 0
	}
	availBelow := winH - margin - (trigger.Origin.Y.AsF32() + trigger.Size.Height.AsF32())
	if availBelow < 0 {
		availBelow = 0
	}
	switch preferred {
	case "right":
		if popupW <= availRight {
			return "right"
		}
		if popupW <= availLeft {
			return "left"
		}
		if availRight >= availLeft {
			return "right"
		}
		return "left"
	case "left":
		if popupW <= availLeft {
			return "left"
		}
		if popupW <= availRight {
			return "right"
		}
		if availLeft >= availRight {
			return "left"
		}
		return "right"
	case "bottom":
		if popupH <= availBelow {
			return "bottom"
		}
		if popupH <= availAbove {
			return "top"
		}
		if availBelow >= availAbove {
			return "bottom"
		}
		return "top"
	default: // top and bottom-center variants start from the top arm set
		if popupH <= availAbove {
			return "top"
		}
		if popupH <= availBelow {
			return "bottom"
		}
		if availBelow >= availAbove {
			return "bottom"
		}
		return "top"
	}
}

// panelOrigin resolves the placement and computes the popup origin in
// window coordinates, clamped to the window with a 4px margin.
func (t *Tooltip) panelOrigin(w *gpui.Window, placement string) geometry.Point[geometry.Pixels] {
	win := w.LogicalContentSize()
	winW, winH := win.Width.AsF32(), win.Height.AsF32()
	tb := t.triggerBounds
	pw := t.panelSize.Width.AsF32()
	ph := t.panelSize.Height.AsF32()
	if pw <= 0 {
		pw = winW - 8
		if t.maxWidth > 0 && t.maxWidth+24 < pw {
			pw = t.maxWidth + 24
		}
	}
	if ph <= 0 {
		ph = 64 // first-frame estimate; the stored size corrects next frame
	}
	side := resolveSide(placement, tb, pw, ph, winW, winH)
	gap := t.offset
	tLeft, tTop := tb.Origin.X.AsF32(), tb.Origin.Y.AsF32()
	tRight := tLeft + tb.Size.Width.AsF32()
	tBottom := tTop + tb.Size.Height.AsF32()
	tCenterX := (tLeft + tRight) / 2
	tCenterY := (tTop + tBottom) / 2
	var x, y float32
	switch side {
	case "top":
		x, y = tCenterX-pw/2, tTop-ph-gap
	case "bottom":
		x, y = tCenterX-pw/2, tBottom+gap
	case "left":
		x, y = tLeft-pw-gap, tCenterY-ph/2
	default: // right
		x, y = tRight+gap, tCenterY-ph/2
	}
	const margin = float32(4)
	if x+pw > winW-margin {
		x = winW - margin - pw
	}
	if x < margin {
		x = margin
	}
	if y+ph > winH-margin {
		y = winH - margin - ph
	}
	if y < margin {
		y = margin
	}
	return geometry.PointPixels(x, y)
}

// buildPanel builds the popup surface (12px inset, popover styling) and
// its Attach-based placement with flip-to-fit and a 4px window margin.
func (t *Tooltip) buildPanel(w *gpui.Window, placement string) *elements.Anchored {
	tt := themed(w)

	outer := elements.NewDiv()
	outer.ID(idFor("tooltip-panel", t.anchorID))
	ost := outer.StyleRef()
	ost.FlexCol()
	ost.Px(def(12))
	ost.Py(def(12))

	surface := elements.NewDiv()
	surface.ID(idFor("tooltip-panel-surface", t.anchorID))
	sst := surface.StyleRef()
	ovlApplySurface(w, surface)
	sst.ShadowMd()
	sst.Rounded(abs(tt.Radius))
	sst.Flex()
	sst.ItemsCenter()
	sst.JustifyBetween()
	sst.SetGap(def(12))
	sst.Px(def(8))
	sst.Py(def(2))
	if t.maxWidth > 0 {
		sst.MaxW(px(t.maxWidth))
	}

	contentWrap := elements.NewDiv()
	cst := contentWrap.StyleRef()
	cst.Flex1()
	cst.MinW_0()
	cst.OverflowHidden()
	if t.text != "" {
		contentWrap.Child(labelText(t.text, tt.PopoverForeground, tt.FontSizeSm))
	} else if t.content != nil {
		contentWrap.Child(t.content)
	}
	surface.Child(contentWrap)
	if t.keyBinding != "" {
		kw := elements.NewDiv()
		kw.StyleRef().FlexNone()
		kw.Child(NewKbdLabel(t.keyBinding).Appearance(false))
		surface.Child(kw)
	}

	// Enter transition: slide 4px into place. (No opacity fade: an idle
	// window may not draw the frames needed to advance the animation, which
	// would leave the panel invisible until the next input event.)
	animID := idFor("tooltip-enter", t.anchorID+"-"+itoa(t.enterEpoch))
	animated := elements.WithAnimation(animID, elements.NewAnimation(150).WithEasing(elements.EaseOutCubic()), surface,
		func(child gpui.Element, frac float32) gpui.Element {
			d := elements.NewDiv()
			dst := d.StyleRef()
			dst.Pt(def((1 - frac) * 4))
			d.Child(child)
			return d
		})
	outer.Child(animated)
	t.panelEl = outer

	// Hovering the surface itself keeps the tooltip visible; leaving it
	// hides (unless the pointer went back to the trigger).
	outer.OnHover(func(hovered bool, w *gpui.Window) {
		t.panelHover = hovered
		if hovered {
			t.pendingHide = 0
		}
		t.savePersist(w)
		if !hovered && !t.controlled && !t.hoverOpen {
			w.Refresh()
		}
	})
	// A press anywhere else dismisses the tooltip.
	outer.OnMouseDownOut(func(_ platform.MouseDownEvent, w *gpui.Window) {
		if !t.controlled && (t.hoverOpen || t.panelHover) {
			t.hoverOpen = false
			t.panelHover = false
			t.savePersist(w)
			w.Refresh()
		}
	})

	origin := t.panelOrigin(w, placement)
	return elements.NewAnchored(outer).
		Position(origin).
		AnchorCorner(style.AnchorCornerTopLeft).
		SnapToWindowWithMargin(geometry.AllEdges(geometry.Px(4)))
}
