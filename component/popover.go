package component

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// ovlAnchorCounter hands every anchored overlay component a unique anchor id
// so several popovers can coexist in one window.
var ovlAnchorCounter int64

// ovlNextAnchorID returns a fresh anchor id with the given prefix.
func ovlNextAnchorID(prefix string) string {
	n := atomic.AddInt64(&ovlAnchorCounter, 1)
	return fmt.Sprintf("%s-%d", prefix, n)
}

// Popover is an anchored floating surface (the kit popover): the trigger is
// rendered in place, the content floats next to it (Placement, default
// "bottom") and closes when a press lands outside of it.
type Popover struct {
	trigger         gpui.Element
	content         gpui.Element
	open            bool
	placement       string // "bottom" | "top" | "left" | "right"
	offset          float32
	width           float32
	triggerOnClick  bool
	overlayClosable bool
	onOpenChange    func(open bool, w *gpui.Window)
	anchorID        string

	root *elements.Div
}

// NewPopover creates a closed popover with the given trigger and content
// elements.
func NewPopover(trigger, content gpui.Element) *Popover {
	return &Popover{
		trigger:         trigger,
		content:         content,
		placement:       "bottom",
		offset:          4,
		triggerOnClick:  true,
		overlayClosable: true,
		anchorID:        ovlNextAnchorID("popover"),
	}
}

// Open sets the initial open state.
func (p *Popover) Open(v bool) *Popover { p.open = v; return p }

// IsOpen reports whether the popover is currently open.
func (p *Popover) IsOpen() bool { return p.open }

// SetOpen opens or closes the popover without firing callbacks.
func (p *Popover) SetOpen(v bool) { p.open = v }

// OnOpenChange registers the open-state change handler.
func (p *Popover) OnOpenChange(f func(open bool, w *gpui.Window)) *Popover {
	p.onOpenChange = f
	return p
}

// Placement sets the side of the trigger the popover appears on: "bottom"
// (default), "top", "left" or "right".
func (p *Popover) Placement(s string) *Popover { p.placement = s; return p }

// Offset sets the gap between trigger and popover (default 8).
func (p *Popover) Offset(v float32) *Popover { p.offset = v; return p }

// Width sets an explicit popover width (0 hug the content).
func (p *Popover) Width(v float32) *Popover { p.width = v; return p }

// TriggerOnClick controls whether clicking the trigger toggles the popover
// (default true).
func (p *Popover) TriggerOnClick(v bool) *Popover { p.triggerOnClick = v; return p }

// OverlayClosable controls whether pressing outside the panel closes the
// popover (default true).
func (p *Popover) OverlayClosable(v bool) *Popover { p.overlayClosable = v; return p }

// ElementID implements gpui.Element.
func (p *Popover) ElementID() gpui.ElementId {
	if p.root == nil {
		return gpui.ElementId{}
	}
	return p.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (p *Popover) RequestLayout(w *gpui.Window) { p.root = mountRoot(p.build(w), w) }

// Prepaint implements gpui.Element.
func (p *Popover) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(p.root, w, bounds)
}

// Paint implements gpui.Element.
func (p *Popover) Paint(w *gpui.Window) { p.root.Paint(w) }

// setOpen transitions the open state and fires the change handler.
func (p *Popover) setOpen(v bool, w *gpui.Window) {
	if p.open == v {
		return
	}
	p.open = v
	if p.onOpenChange != nil {
		p.onOpenChange(v, w)
	}
}

func (p *Popover) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	placement := sanitizePlacement(p.placement)
	root := elements.NewDiv()
	root.ID(idFor("popover", p.anchorID))
	st := root.StyleRef()
	st.Flex()
	st.TextColor(t.Foreground)

	// Trigger wrapper: a positioned ancestor holding the trigger and the
	// invisible anchor ghost on the placement edge.
	wrap := elements.NewDiv()
	wrap.ID(idFor("popover-trigger", p.anchorID))
	wst := wrap.StyleRef()
	wst.Relative()
	wst.Flex()
	if p.triggerOnClick && p.trigger != nil {
		wrap.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			p.setOpen(!p.open, w)
			w.Refresh()
		})
	}
	if p.trigger != nil {
		wrap.Child(p.trigger)
	}
	ghost := ovlAnchorGhost(p.anchorID, placement)
	wrap.Child(ghost)
	if p.open {
		// The Anchored resolves the anchor id during prepaint; register the
		// ghost copy that is actually mounted in the tree this frame.
		elements.RegisterAnchor(w, p.anchorID, ghost)
		root.Child(elements.NewDeferred(p.buildPanel(w, placement)))
	}
	root.Child(wrap)
	return root
}

// buildPanel builds the floating surface and its Anchored placement.
func (p *Popover) buildPanel(w *gpui.Window, placement string) *elements.Anchored {
	t := themed(w)
	panel := elements.NewDiv()
	panel.ID(idFor("popover-panel", p.anchorID))
	pst := panel.StyleRef()
	ovlApplySurface(w, panel)
	pst.ShadowMd()
	pst.FlexCol()
	pst.P(def(12))
	pst.TextColor(t.PopoverForeground)
	if p.width > 0 {
		pst.W(px(p.width))
	}
	if p.content != nil {
		panel.Child(p.content)
	}
	// Presses outside the panel close the popover; presses on the trigger
	// are left to the trigger's own toggle handler.
	panel.OnMouseDownOut(func(ev platform.MouseDownEvent, w *gpui.Window) {
		if !p.overlayClosable {
			return
		}
		if p.trigger != nil {
			if tb := w.ElementBounds(p.trigger); ovlPointInBounds(ev.Position, tb) {
				return
			}
		}
		p.setOpen(false, w)
		w.Refresh()
	})

	corner, off := ovlAnchorCorner(placement, p.offset)
	return elements.NewAnchored(panel).
		Anchor(p.anchorID).
		AnchorCorner(corner).
		Offset(off).
		SnapToWindow(true)
}

// sanitizePlacement normalizes a placement string for the ghost/anchored
// helpers (unknown values fall back to "bottom").
func sanitizePlacement(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "top":
		return "top"
	case "top-center":
		return "top-center"
	case "bottom-center":
		return "bottom-center"
	case "left":
		return "left"
	case "right":
		return "right"
	default:
		return "bottom"
	}
}
