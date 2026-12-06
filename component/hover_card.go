package component

import (
	"time"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// HoverCard is a hover-triggered popover for rich previews (the kit
// hover-card): entering the trigger opens the card after OpenDelayMS,
// leaving hides it after HideDelayMS. Resting the pointer on the card keeps
// it open.
type HoverCard struct {
	trigger         gpui.Element
	content         gpui.Element
	placement       string // "bottom" (default) | "top" | "left" | "right"
	offset          float32
	openDelayMS     int64
	hideDelayMS     int64
	open            bool
	controlled      bool
	opened          bool // non-controlled hover-driven state
	hovering        bool
	panelHover      bool
	pendingOpenAtMS int64
	pendingHideAtMS int64
	onOpenChange    func(open bool, w *gpui.Window)
	anchorID        string

	root *elements.Div
}

// NewHoverCard creates a hover card for the given trigger and content.
func NewHoverCard(trigger, content gpui.Element) *HoverCard {
	return &HoverCard{
		trigger:     trigger,
		content:     content,
		placement:   "top-center",
		offset:      4,
		openDelayMS: 600,
		hideDelayMS: 300,
		anchorID:    ovlNextAnchorID("hover-card"),
	}
}

// Placement sets the side of the trigger the card appears on: "bottom"
// (default), "top", "left" or "right".
func (h *HoverCard) Placement(s string) *HoverCard { h.placement = s; return h }

// Offset sets the gap between trigger and card.
func (h *HoverCard) Offset(v float32) *HoverCard { h.offset = v; return h }

// OpenDelayMS sets the hover delay before the card opens (default 600).
func (h *HoverCard) OpenDelayMS(ms int64) *HoverCard { h.openDelayMS = ms; return h }

// HideDelayMS sets the delay before the card hides after the pointer
// leaves (default 300).
func (h *HoverCard) HideDelayMS(ms int64) *HoverCard { h.hideDelayMS = ms; return h }

// Open pins the card open/closed (controlled mode: the delays only shape
// the reported OnOpenChange intent, visibility follows Open).
func (h *HoverCard) Open(v bool) *HoverCard { h.open = v; h.controlled = true; return h }

// IsOpen reports whether the card is currently visible.
func (h *HoverCard) IsOpen() bool {
	if h.controlled {
		return h.open
	}
	return h.opened
}

// SetOpen overrides the controlled open state.
func (h *HoverCard) SetOpen(v bool) { h.open = v; h.controlled = true }

// OnOpenChange registers the open-state change handler.
func (h *HoverCard) OnOpenChange(f func(open bool, w *gpui.Window)) *HoverCard {
	h.onOpenChange = f
	return h
}

// ElementID implements gpui.Element.
func (h *HoverCard) ElementID() gpui.ElementId {
	if h.root == nil {
		return gpui.ElementId{}
	}
	return h.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (h *HoverCard) RequestLayout(w *gpui.Window) {
	h.resolvePending(w)
	h.root = mountRoot(h.build(w), w)
}

// Prepaint implements gpui.Element.
func (h *HoverCard) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(h.root, w, bounds)
}

// Paint implements gpui.Element.
func (h *HoverCard) Paint(w *gpui.Window) { h.root.Paint(w) }

// resolvePending applies elapsed hover delays (frames drive the state
// machine; one-shot timers request the frames in interactive hosts).
func (h *HoverCard) resolvePending(w *gpui.Window) {
	if h.controlled {
		return
	}
	now := w.NowMilliseconds()
	if !h.opened && h.pendingOpenAtMS > 0 && now >= h.pendingOpenAtMS {
		h.opened = true
		h.pendingOpenAtMS = 0
	}
	if h.opened && h.pendingHideAtMS > 0 && now >= h.pendingHideAtMS && !h.hovering && !h.panelHover {
		h.opened = false
		h.pendingHideAtMS = 0
	}
}

// onHover handles a trigger hover transition (the hover intent is reported
// through OnOpenChange in controlled mode as well).
func (h *HoverCard) onHover(hovered bool, w *gpui.Window) {
	now := w.NowMilliseconds()
	if hovered {
		h.hovering = true
		h.pendingHideAtMS = 0
		if !h.controlled && !h.opened {
			h.pendingOpenAtMS = now + h.openDelayMS
			ovlScheduleRefresh(w, time.Duration(h.openDelayMS)*time.Millisecond)
		}
	} else {
		h.hovering = false
		h.pendingOpenAtMS = 0
		if !h.controlled && h.opened {
			h.pendingHideAtMS = now + h.hideDelayMS
			ovlScheduleRefresh(w, time.Duration(h.hideDelayMS)*time.Millisecond)
		}
	}
	if h.onOpenChange != nil {
		h.onOpenChange(hovered, w)
	}
}

func (h *HoverCard) build(w *gpui.Window) *elements.Div {
	placement := sanitizePlacement(h.placement)
	root := elements.NewDiv()
	root.ID(idFor("hover-card", h.anchorID))
	st := root.StyleRef()
	st.Flex()

	wrap := elements.NewDiv()
	wrap.ID(idFor("hover-card-trigger", h.anchorID))
	wst := wrap.StyleRef()
	wst.Relative()
	wst.Flex()
	if h.trigger != nil {
		wrap.Child(h.trigger)
	}
	wrap.OnHover(func(hovered bool, w *gpui.Window) { h.onHover(hovered, w) })
	ghost := ovlAnchorGhost(h.anchorID, placement)
	wrap.Child(ghost)
	if h.IsOpen() {
		elements.RegisterAnchor(w, h.anchorID, ghost)
		root.Child(elements.NewDeferred(h.buildPanel(w, placement)))
	}
	root.Child(wrap)
	return root
}

// buildPanel builds the card surface and its Anchored placement.
func (h *HoverCard) buildPanel(w *gpui.Window, placement string) *elements.Anchored {
	panel := elements.NewDiv()
	panel.ID(idFor("hover-card-panel", h.anchorID))
	pst := panel.StyleRef()
	ovlApplySurface(w, panel)
	pst.ShadowMd()
	pst.FlexCol()
	pst.P(def(12))
	if h.content != nil {
		panel.Child(h.content)
	}
	panel.OnHover(func(hovered bool, w *gpui.Window) {
		h.panelHover = hovered
		if hovered {
			h.pendingHideAtMS = 0
		} else if !h.controlled && h.opened && !h.hovering {
			h.pendingHideAtMS = w.NowMilliseconds() + h.hideDelayMS
			ovlScheduleRefresh(w, time.Duration(h.hideDelayMS)*time.Millisecond)
		}
	})
	// A press anywhere else dismisses the card immediately.
	panel.OnMouseDownOut(func(_ platform.MouseDownEvent, w *gpui.Window) {
		if !h.controlled && h.opened {
			h.opened = false
			h.pendingHideAtMS = 0
			h.pendingOpenAtMS = 0
			w.Refresh()
		}
	})

	corner, off := ovlAnchorCorner(placement, h.offset)
	return elements.NewAnchored(panel).
		Anchor(h.anchorID).
		AnchorCorner(corner).
		Offset(off).
		SnapToWindow(true)
}
