package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// defaultScrollbarWidth is the overlay scrollbar thickness.
const defaultScrollbarWidth float32 = 8

// scrollMode selects which axes scroll.
type scrollMode int

const (
	scrollVertical scrollMode = iota
	scrollHorizontal
	scrollBoth
)

// Scrollable is a drop-in scroll container with a styled overlay scrollbar
// (the kit scrollable): the content scrolls in a viewport whose offsets are
// observed through an elements.ScrollHandle.
type Scrollable struct {
	content        gpui.Element
	width          float32
	height         float32
	naturalWidth   float32
	mode           scrollMode
	scrollbarWidth float32
	followBottom   bool
	onScroll       func(offset geometry.Point[geometry.Pixels], w *gpui.Window)
	handle         *elements.ScrollHandle
	root           *elements.Div

	// scrollbar drag state, frozen at press time so the thumb stays under
	// the pointer even if the content extent changes mid-drag.
	dragAxis        int // 0 none, 1 vertical, 2 horizontal
	dragStart       float32
	dragStartOffset float32
	dragMax         float32
	dragTravel      float32
}

// NewScrollable wraps content in a vertically scrolling viewport.
func NewScrollable(content gpui.Element) *Scrollable {
	return &Scrollable{
		content:        content,
		mode:           scrollVertical,
		scrollbarWidth: defaultScrollbarWidth,
		handle:         elements.NewScrollHandle(),
	}
}

// Height fixes the viewport height in logical pixels (default: fill parent).
func (s *Scrollable) Height(h float32) *Scrollable { s.height = h; return s }

// Width fixes the viewport width in logical pixels (default: fill parent).
func (s *Scrollable) Width(w float32) *Scrollable { s.width = w; return s }

// Vertical restricts scrolling to the vertical axis (default).
func (s *Scrollable) Vertical() *Scrollable { s.mode = scrollVertical; return s }

// Horizontal restricts scrolling to the horizontal axis.
func (s *Scrollable) Horizontal() *Scrollable { s.mode = scrollHorizontal; return s }

// Both enables scrolling on both axes.
func (s *Scrollable) Both() *Scrollable { s.mode = scrollBoth; return s }

// ContentWidth sets the scrolled content's natural width. A horizontally
// scrollable viewport needs this when its content is wider than the
// viewport: the inner sizing box otherwise stretches to the viewport and
// the overflow is invisible to the scroll extent.
func (s *Scrollable) ContentWidth(w float32) *Scrollable { s.naturalWidth = w; return s }

// ScrollbarWidth sets the overlay scrollbar thickness (default 8; <= 0 hides
// the painted scrollbar).
func (s *Scrollable) ScrollbarWidth(w float32) *Scrollable { s.scrollbarWidth = w; return s }

// FollowBottom arms bottom-following: the viewport stays pinned to the newest
// content bottom until the user scrolls away (the framework clears
// autoscroll on user scroll input). Call again to re-arm.
func (s *Scrollable) FollowBottom() *Scrollable {
	s.followBottom = true
	if s.handle != nil {
		s.handle.Autoscroll()
	}
	return s
}

// OnScroll registers a handler fired on user scroll with the live offset.
func (s *Scrollable) OnScroll(f func(offset geometry.Point[geometry.Pixels], w *gpui.Window)) *Scrollable {
	s.onScroll = f
	return s
}

// Content replaces the scrolled content while keeping the scroll position.
// Reuse one Scrollable across frames and call Content with the rebuilt inner
// element so the viewport offset survives.
func (s *Scrollable) Content(e gpui.Element) *Scrollable {
	s.content = e
	return s
}

// ScrollOffset returns the live scroll offset (<= 0 on Y by window
// convention: scrolling down decreases Y). Use Top/Left on the same
// values for logical positive offsets.
func (s *Scrollable) ScrollOffset() geometry.Point[geometry.Pixels] {
	if s.handle == nil {
		return geometry.Point[geometry.Pixels]{}
	}
	return s.handle.Offset()
}

// Handle exposes the underlying scroll handle for programmatic scrolling
// (SetTop, ScrollToBottom, Autoscroll...).
func (s *Scrollable) Handle() *elements.ScrollHandle { return s.handle }

// ElementID implements gpui.Element.
func (s *Scrollable) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Scrollable) RequestLayout(w *gpui.Window) {
	s.root = mountRoot(s.build(w), w)
}

// Prepaint implements gpui.Element.
func (s *Scrollable) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Scrollable) Paint(w *gpui.Window) {
	s.root.Paint(w)
	s.paintScrollbars(w)
}

func (s *Scrollable) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	viewport := elements.NewDiv()
	viewport.ID(idFor("scrollable", nil))
	st := viewport.StyleRef()
	st.Flex()
	st.MinW_0()
	st.BgColor(t.Background)
	switch s.mode {
	case scrollVertical:
		st.FlexCol()
		st.OverflowYScroll()
		st.OverflowXHidden()
	case scrollHorizontal:
		st.FlexCol()
		st.OverflowXScroll()
		st.OverflowYHidden()
	default:
		st.FlexCol()
		st.OverflowYScroll()
		st.OverflowXScroll()
	}
	if s.scrollbarWidth > 0 {
		st.SetScrollbarWidth(abs(s.scrollbarWidth))
	}
	if s.width > 0 {
		st.W(px(s.width))
	} else {
		st.W_Full()
	}
	if s.height > 0 {
		st.H(px(s.height))
	} else {
		st.H_Full()
	}
	viewport.TrackScroll(s.handle)
	if s.onScroll != nil {
		// A custom scroll listener replaces the div's default offset
		// translation, so this handler performs it: vertical wheel over a
		// vertical viewport (and shift+wheel horizontally) plus native
		// horizontal deltas, then reports the live offset.
		viewport.OnScroll(func(e platform.ScrollEvent, w *gpui.Window) {
			delta := e.Delta.PixelDelta(geometry.Px(20))
			// Shift+vertical-wheel pans horizontally, matching the default
			// scroll container on platforms without native X deltas.
			if e.Modifiers.Shift && delta.X.AsF32() == 0 && delta.Y.AsF32() != 0 {
				delta = geometry.Point[geometry.Pixels]{X: delta.Y, Y: geometry.Px(0)}
			}
			dx := -delta.X.AsF32()
			dy := -delta.Y.AsF32()
			if dx == 0 && dy != 0 && s.mode == scrollHorizontal {
				// A plain vertical wheel scrolls a horizontal viewport
				// sideways, the standard behavior for a one-axis strip.
				dx, dy = dy, 0
			}
			if dx != 0 && (s.mode == scrollHorizontal || s.mode == scrollBoth) {
				s.handle.ScrollLeftBy(dx)
			}
			if dy != 0 && (s.mode == scrollVertical || s.mode == scrollBoth) {
				s.handle.ScrollTopBy(dy)
			}
			w.Refresh()
			s.onScroll(s.handle.Offset(), w)
		})
	}

	inner := elements.NewDiv()
	is := inner.StyleRef()
	is.FlexCol()
	is.MinW_0()
	if s.naturalWidth > 0 {
		is.W(px(s.naturalWidth))
		is.FlexNone()
	} else if s.mode != scrollVertical {
		// Horizontal scrolling: the inner box must hug the content width
		// (align-self start + auto width shrink-to-fit), otherwise it
		// stretches to the viewport and wide content is clipped with no
		// scroll extent.
		is.SelfStart()
	} else {
		is.W_Full()
	}
	if s.content != nil {
		inner.Child(s.content)
	}
	viewport.Child(inner)
	return viewport
}

// paintScrollbars paints the overlay track+thumb pairs for the enabled axes.
func (s *Scrollable) paintScrollbars(w *gpui.Window) {
	if s.scrollbarWidth <= 0 || s.handle == nil {
		return
	}
	bounds := w.ElementBounds(s)
	if bounds.Size.Width <= 0 || bounds.Size.Height <= 0 {
		return
	}
	t := themed(w)
	width := geometry.Px(s.scrollbarWidth)

	vertical := s.mode == scrollVertical || s.mode == scrollBoth
	if vertical && s.handle.MaxTop().AsF32() > 0 {
		viewportH := bounds.Size.Height.AsF32()
		contentH := s.handle.ContentSize().Height.AsF32()
		thumbH := viewportH * (viewportH / maxF32(contentH, viewportH))
		if thumbH > viewportH {
			thumbH = viewportH
		}
		travel := viewportH - thumbH
		progress := s.handle.Top().AsF32() / s.handle.MaxTop().AsF32()
		track := geometry.Bounds[geometry.Pixels]{
			Origin: geometry.Point[geometry.Pixels]{
				X: bounds.Origin.X.Add(bounds.Size.Width.Sub(width)),
				Y: bounds.Origin.Y,
			},
			Size: geometry.Size[geometry.Pixels]{Width: width, Height: bounds.Size.Height},
		}
		w.PaintQuad(scrollbarQuadStyle(t.ScrollbarBackground.Opacity(0.5)), track)
		thumb := geometry.Bounds[geometry.Pixels]{
			Origin: geometry.Point[geometry.Pixels]{
				X: track.Origin.X,
				Y: bounds.Origin.Y.Add(geometry.Px(clampF32(progress, 0, 1) * travel)),
			},
			Size: geometry.Size[geometry.Pixels]{Width: width, Height: geometry.Px(thumbH)},
		}
		w.PaintQuad(scrollbarQuadStyle(t.ScrollbarThumbBackground.Opacity(0.6)), thumb)
		s.registerScrollbarDrag(w, track, true, thumb, travel, thumbH)
	}

	horizontal := s.mode == scrollHorizontal || s.mode == scrollBoth
	if horizontal && s.handle.MaxLeft().AsF32() > 0 {
		viewportW := bounds.Size.Width.AsF32()
		contentW := s.handle.ContentSize().Width.AsF32()
		thumbW := viewportW * (viewportW / maxF32(contentW, viewportW))
		if thumbW > viewportW {
			thumbW = viewportW
		}
		travel := viewportW - thumbW
		progress := s.handle.Left().AsF32() / s.handle.MaxLeft().AsF32()
		track := geometry.Bounds[geometry.Pixels]{
			Origin: geometry.Point[geometry.Pixels]{
				X: bounds.Origin.X,
				Y: bounds.Origin.Y.Add(bounds.Size.Height.Sub(width)),
			},
			Size: geometry.Size[geometry.Pixels]{Width: bounds.Size.Width, Height: width},
		}
		w.PaintQuad(scrollbarQuadStyle(t.ScrollbarBackground.Opacity(0.5)), track)
		thumb := geometry.Bounds[geometry.Pixels]{
			Origin: geometry.Point[geometry.Pixels]{
				X: bounds.Origin.X.Add(geometry.Px(clampF32(progress, 0, 1) * travel)),
				Y: track.Origin.Y,
			},
			Size: geometry.Size[geometry.Pixels]{Width: geometry.Px(thumbW), Height: width},
		}
		w.PaintQuad(scrollbarQuadStyle(t.ScrollbarThumbBackground.Opacity(0.6)), thumb)
		s.registerScrollbarDrag(w, track, false, thumb, travel, thumbW)
	}
}

// registerScrollbarDrag installs the grab-zone hitbox and press/drag/release
// handlers for one scrollbar axis. Pressing the thumb drags it; pressing the
// track jumps the thumb to the pointer. The press is captured and stopped so
// the content underneath (e.g. editor text selection) never sees it.
func (s *Scrollable) registerScrollbarDrag(
	w *gpui.Window,
	track geometry.Bounds[geometry.Pixels],
	vertical bool,
	thumbBounds geometry.Bounds[geometry.Pixels],
	travel, thumbLen float32,
) {
	axis := 2
	getOffset := func() float32 { return s.handle.Left().AsF32() }
	getMax := func() float32 { return s.handle.MaxLeft().AsF32() }
	setOffset := func(v float32) { s.handle.SetLeft(geometry.Px(v)) }
	coord := func(p geometry.Point[geometry.Pixels]) float32 { return p.X.AsF32() }
	grab := track
	if vertical {
		axis = 1
		getOffset = func() float32 { return s.handle.Top().AsF32() }
		getMax = func() float32 { return s.handle.MaxTop().AsF32() }
		setOffset = func(v float32) { s.handle.SetTop(geometry.Px(v)) }
		coord = func(p geometry.Point[geometry.Pixels]) float32 { return p.Y.AsF32() }
		grabW := maxF32(12, track.Size.Width.AsF32())
		grab.Origin.X = track.Origin.X.Add(track.Size.Width).Sub(geometry.Px(grabW))
		grab.Size.Width = geometry.Px(grabW)
	} else {
		grabH := maxF32(12, track.Size.Height.AsF32())
		grab.Origin.Y = track.Origin.Y.Add(track.Size.Height).Sub(geometry.Px(grabH))
		grab.Size.Height = geometry.Px(grabH)
	}
	hitbox := w.InsertHitbox(grab, gpui.HitboxBlockMouseExceptScroll)

	apply := func(v float32) {
		setOffset(v)
		w.Refresh()
		if s.onScroll != nil {
			s.onScroll(s.handle.Offset(), w)
		}
	}

	w.OnMouseEvent("down", platform.ButtonLeft, hitbox, false, func(ev any, phase gpui.DispatchPhase, w *gpui.Window) {
		if phase != gpui.BubblePhase {
			return
		}
		e := ev.(platform.MouseDownEvent)
		if !hitbox.IsHovered(w) {
			return
		}
		thumbStart := coord(thumbBounds.Origin)
		inThumb := coord(e.Position) >= thumbStart && coord(e.Position) <= thumbStart+thumbLen
		s.dragAxis = axis
		s.dragMax = getMax()
		s.dragTravel = travel
		s.dragStart = coord(e.Position)
		if !inThumb && travel > 0 {
			// Track press: jump the thumb center to the pointer.
			rel := clampF32(s.dragStart-coord(track.Origin)-thumbLen/2, 0, travel)
			s.dragStartOffset = rel / travel * s.dragMax
			apply(s.dragStartOffset)
		} else {
			s.dragStartOffset = getOffset()
		}
		w.CapturePointer(hitbox.ID)
		w.StopPropagation()
	})

	w.OnMouseEvent("move", platform.ButtonLeft, hitbox, false, func(ev any, phase gpui.DispatchPhase, w *gpui.Window) {
		if phase != gpui.BubblePhase || s.dragAxis != axis {
			return
		}
		e := ev.(platform.MouseMoveEvent)
		if !e.Dragging() {
			return
		}
		if s.dragTravel <= 0 {
			return
		}
		next := s.dragStartOffset + (coord(e.Position)-s.dragStart)/s.dragTravel*s.dragMax
		apply(clampF32(next, 0, s.dragMax))
		w.StopPropagation()
	})

	w.OnMouseEvent("up", platform.ButtonLeft, hitbox, false, func(ev any, phase gpui.DispatchPhase, w *gpui.Window) {
		if phase != gpui.BubblePhase || s.dragAxis != axis {
			return
		}
		s.dragAxis = 0
		w.ReleasePointer()
		w.Refresh()
	})
}

// maxF32 returns the larger of two values.
func maxF32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

// clampF32 clamps v into [lo, hi].
func clampF32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
