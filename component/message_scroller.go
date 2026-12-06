package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// defaultScrollerSpacing is the vertical gap between messages.
const defaultScrollerSpacing float32 = 12

// defaultScrollerPadding is the padding around the message viewport.
const defaultScrollerPadding float32 = 12

// MessageScroller renders an auto-scrolling list of messages (the kit
// message_scroller): messages added with Add are appended to the bottom, and
// while the view follows the tail new messages keep the viewport pinned to
// the newest row.
type MessageScroller struct {
	items    []gpui.Element
	follow   bool
	reversed bool
	spacing  float32
	padding  float32

	// list is the frame's virtualized list element.
	list *elements.List

	// scroll bookkeeping mirrored from the list's scroll handler.
	atBottom            bool
	lastTop             int
	lastView            int
	lastTotal           int
	onScroll            func(top int, visible int, total int)
	scrollBottomPending bool
	root                *elements.Div
}

// NewMessageScroller creates an empty message scroller with tail-following
// enabled and the default spacing (12) and padding (12).
func NewMessageScroller() *MessageScroller {
	return &MessageScroller{
		follow:   true,
		spacing:  defaultScrollerSpacing,
		padding:  defaultScrollerPadding,
		atBottom: true,
	}
}

// Add appends a message element to the scroller. The element is rendered by
// the virtualized list; rebuild the element's own state each frame as usual.
func (s *MessageScroller) Add(e gpui.Element) *MessageScroller {
	if e == nil {
		return s
	}
	s.items = append(s.items, e)
	return s
}

// Count returns the number of messages.
func (s *MessageScroller) Count() int { return len(s.items) }

// AtBottom reports whether the viewport currently shows the last message.
func (s *MessageScroller) AtBottom() bool {
	if s.lastTotal == 0 {
		return true
	}
	return s.atBottom
}

// ScrollToBottom scrolls the viewport to the newest message on the next
// frame (and re-engages tail-following).
func (s *MessageScroller) ScrollToBottom() *MessageScroller {
	s.scrollBottomPending = true
	return s
}

// Follow enables or disables tail-following: while enabled and the view sits
// at the bottom, newly added messages keep the viewport pinned there;
// scrolling away pauses following until the bottom is reached again.
func (s *MessageScroller) Follow(v bool) *MessageScroller { s.follow = v; return s }

// Reverse flips the rendering order so the last added message is shown first
// (bottom-anchored feeds that prepend items).
func (s *MessageScroller) Reverse(v bool) *MessageScroller { s.reversed = v; return s }

// Reversed reports whether the rendering order is flipped.
func (s *MessageScroller) Reversed() bool { return s.reversed }

// Spacing sets the vertical gap between messages (default 12).
func (s *MessageScroller) Spacing(v float32) *MessageScroller {
	if v >= 0 {
		s.spacing = v
	}
	return s
}

// Padding sets the viewport padding (default 12).
func (s *MessageScroller) Padding(v float32) *MessageScroller {
	if v >= 0 {
		s.padding = v
	}
	return s
}

// OnScroll registers a handler fired after each frame with the index of the
// message at the top of the viewport, the number of visible messages and the
// total count.
func (s *MessageScroller) OnScroll(f func(top int, visible int, total int)) *MessageScroller {
	s.onScroll = f
	return s
}

// ElementID implements gpui.Element.
func (s *MessageScroller) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *MessageScroller) RequestLayout(w *gpui.Window) {
	s.root = mountRoot(s.build(w), w)
}

// Prepaint implements gpui.Element.
func (s *MessageScroller) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *MessageScroller) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *MessageScroller) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("message-scroller", nil))
	st := root.StyleRef()
	st.Flex()
	st.FlexCol()
	st.W_Full()
	st.H_Full()
	st.OverflowHidden()
	if s.padding > 0 {
		st.Px(def(s.padding))
		st.Py(def(s.padding))
	}
	st.BgColor(t.Background)
	st.TextColor(t.Foreground)

	count := len(s.items)
	render := func(ix int, w *gpui.Window) gpui.Element {
		if ix < 0 || ix >= len(s.items) {
			return elements.NewDiv()
		}
		idx := ix
		if s.reversed {
			idx = len(s.items) - 1 - ix
		}
		item := elements.NewDiv()
		ist := item.StyleRef()
		ist.W_Full()
		if s.spacing > 0 {
			ist.Pb(def(s.spacing))
		}
		item.Child(s.items[idx])
		return item
	}

	list := elements.NewList(count, render)
	lst := list.StyleRef()
	lst.Flex1()
	lst.W_Full()
	if s.follow {
		list.FollowBottom()
	}
	list.WithScrollbar()
	list.OnScrollHandler(func(top int, viewport int, total int) {
		s.lastTop = top
		s.lastView = viewport
		s.lastTotal = total
		atBottom := total == 0 || top+viewport >= total
		s.atBottom = atBottom
		if s.onScroll != nil {
			s.onScroll(top, viewport, total)
		}
	})
	if s.scrollBottomPending && count > 0 {
		list.ScrollToStrict(count-1, elements.ScrollBottom)
	}
	s.scrollBottomPending = false
	s.list = list
	root.Child(list)
	return root
}

// List exposes the frame's underlying list element (read-only access for
// advanced callers; the instance is rebuilt every frame).
func (s *MessageScroller) List() *elements.List { return s.list }
