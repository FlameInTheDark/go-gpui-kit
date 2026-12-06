package component

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// Sheet is a side-panel overlay (the kit sheet): when open, a dimming
// layer covers the window and a surface panel hugs the requested window
// edge ("right" default, "left", "top" or "bottom").
type Sheet struct {
	content       gpui.Element
	footer        gpui.Element
	side          string // "left" | "right" | "top" | "bottom"
	width         float32
	height        float32
	open          bool
	title         string
	noOverlay     bool
	overlayLocked bool
	onOpenChange  func(open bool, w *gpui.Window)

	root *elements.Div
}

// NewSheet creates a closed sheet showing the given content element.
func NewSheet(content gpui.Element) *Sheet {
	return &Sheet{content: content, side: "right", width: 350}
}

// Side sets the window edge the panel hugs: "right" (default), "left",
// "top" or "bottom".
func (s *Sheet) Side(side string) *Sheet { s.side = side; return s }

// Width sets the panel width for left/right sheets (default 320). For
// bottom sheets the value is used as the panel height unless Height is set.
func (s *Sheet) Width(v float32) *Sheet { s.width = v; return s }

// Height sets the panel height for bottom sheets (0 falls back to Width).
func (s *Sheet) Height(v float32) *Sheet { s.height = v; return s }

// Title sets the header title (adds a header with a close button).
func (s *Sheet) Title(t string) *Sheet { s.title = t; return s }

// Footer sets a pinned footer shown below the scrolling body.
func (s *Sheet) Footer(e gpui.Element) *Sheet { s.footer = e; return s }

// Overlay controls the dimming backdrop (default true). Without an overlay
// the panel floats above the page and the page stays interactive.
func (s *Sheet) Overlay(v bool) *Sheet { s.noOverlay = !v; return s }

// OverlayClosable controls whether clicking the dimming backdrop closes the
// sheet (default true).
func (s *Sheet) OverlayClosable(v bool) *Sheet { s.overlayLocked = !v; return s }

// Open sets the initial open state.
func (s *Sheet) Open(v bool) *Sheet { s.open = v; return s }

// IsOpen reports whether the sheet is currently open.
func (s *Sheet) IsOpen() bool { return s.open }

// SetOpen opens or closes the sheet without firing callbacks.
func (s *Sheet) SetOpen(v bool) { s.open = v }

// OnOpenChange registers the open-state change handler.
func (s *Sheet) OnOpenChange(f func(open bool, w *gpui.Window)) *Sheet {
	s.onOpenChange = f
	return s
}

// ElementID implements gpui.Element.
func (s *Sheet) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Sheet) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Sheet) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Sheet) Paint(w *gpui.Window) { s.root.Paint(w) }

// setOpen transitions the open state and fires the change handler.
func (s *Sheet) setOpen(v bool, w *gpui.Window) {
	if s.open == v {
		return
	}
	s.open = v
	if s.onOpenChange != nil {
		s.onOpenChange(v, w)
	}
}

func (s *Sheet) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("sheet", s.title))
	if !s.open {
		return root
	}
	t := themed(w)

	var overlay *elements.Div
	if !s.noOverlay {
		overlay = overlayDim(w)
		overlay.StyleRef().Relative()
		overlay.Occlude()
		if !s.overlayLocked {
			overlay.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) {
				s.setOpen(false, w)
				w.Refresh()
			})
		}
	} else {
		overlay = elements.NewDiv()
		overlay.StyleRef().Relative()
	}

	panel := elements.NewDiv()
	panel.ID(idFor("sheet-panel", s.title))
	pst := panel.StyleRef()
	ovlApplySurface(w, panel)
	pst.ShadowXl()
	pst.Absolute()
	pst.FlexCol()
	pst.TextColor(t.Foreground)
	panel.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) { w.StopPropagation() })

	side := strings.ToLower(strings.TrimSpace(s.side))
	// Leave the custom title bar visible above the sheet
	// (the kit margin_top = TITLE_BAR_HEIGHT).
	top := float32(ovlTitleBarHeight)
	switch side {
	case "left":
		pst.Top(px(top))
		pst.Bottom(px(0))
		pst.Left(px(0))
		pst.W(px(s.width))
	case "top":
		h := s.height
		if h <= 0 {
			h = s.width
		}
		pst.Top(px(top))
		pst.Left(px(0))
		pst.Right(px(0))
		pst.H(px(h))
	case "bottom":
		h := s.height
		if h <= 0 {
			h = s.width
		}
		pst.Left(px(0))
		pst.Right(px(0))
		pst.Bottom(px(0))
		pst.H(px(h))
	default: // right
		pst.Top(px(top))
		pst.Bottom(px(0))
		pst.Right(px(0))
		pst.W(px(s.width))
	}

	if s.title != "" {
		header := elements.NewDiv()
		hst := header.StyleRef()
		hst.Flex()
		hst.ItemsCenter()
		hst.SetGap(def(8))
		hst.Pl(def(16))
		hst.Pr(def(12))
		hst.Py(def(8))
		titleBox := elements.NewDiv()
		tSt := titleBox.StyleRef()
		tSt.Flex1()
		tSt.TextColor(t.Foreground)
		tSt.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeBase)))
		tSt.FontWeight(font.FontWeight(600))
		titleBox.Child(elements.NewText(s.title))
		header.Child(titleBox)
		header.Child(ovlCloseIconButton(w, func(w *gpui.Window) {
			s.setOpen(false, w)
			w.Refresh()
		}))
		panel.Child(header)
	}

	body := elements.NewDiv()
	bst := body.StyleRef()
	bst.Flex1()
	bst.FlexCol()
	bst.P(def(16))
	bst.OverflowYScroll()
	if s.content != nil {
		body.Child(s.content)
	}
	panel.Child(body)

	if s.footer != nil {
		foot := elements.NewDiv()
		fst := foot.StyleRef()
		fst.Flex()
		fst.ItemsCenter()
		fst.JustifyBetween()
		fst.SetGap(def(8))
		fst.Px(def(16))
		fst.Py(def(12))
		foot.Child(s.footer)
		panel.Child(foot)
	}

	if s.noOverlay {
		root.Child(fullWindowOverlay(w, overlay))
		overlay.Child(panel)
	} else {
		overlay.Child(panel)
		root.Child(fullWindowOverlay(w, overlay))
	}
	return root
}
