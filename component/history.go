package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
)

// defaultHistoryLimit is the number of states kept by default.
const defaultHistoryLimit = 100

// History is an undo/redo stack helper (the kit history): a UI model, not an
// element. Push commits a new state, Undo/Redo walk the stacks.
type History[T any] struct {
	past       []T
	future     []T
	current    T
	hasCurrent bool
	limit      int
}

// NewHistory creates an empty history with the default limit (100).
func NewHistory[T any]() *History[T] { return &History[T]{limit: defaultHistoryLimit} }

// Push commits state as the current state: the previous current state moves
// onto the undo stack and the redo stack is discarded.
func (h *History[T]) Push(state T) {
	if h.hasCurrent {
		h.past = append(h.past, h.current)
		if h.limit > 0 && len(h.past) > h.limit {
			h.past = h.past[len(h.past)-h.limit:]
		}
	}
	h.current = state
	h.hasCurrent = true
	h.future = nil
}

// Undo moves one step back and returns the restored state.
func (h *History[T]) Undo() (T, bool) {
	var zero T
	if len(h.past) == 0 {
		return zero, false
	}
	if h.hasCurrent {
		h.future = append(h.future, h.current)
	}
	h.current = h.past[len(h.past)-1]
	h.past = h.past[:len(h.past)-1]
	h.hasCurrent = true
	return h.current, true
}

// Redo moves one step forward and returns the restored state.
func (h *History[T]) Redo() (T, bool) {
	var zero T
	if len(h.future) == 0 {
		return zero, false
	}
	if h.hasCurrent {
		h.past = append(h.past, h.current)
	}
	h.current = h.future[len(h.future)-1]
	h.future = h.future[:len(h.future)-1]
	h.hasCurrent = true
	return h.current, true
}

// CanUndo reports whether Undo has a state to restore.
func (h *History[T]) CanUndo() bool { return len(h.past) > 0 }

// CanRedo reports whether Redo has a state to restore.
func (h *History[T]) CanRedo() bool { return len(h.future) > 0 }

// Len returns the number of stored states (undo stack, current, redo stack).
func (h *History[T]) Len() int {
	n := len(h.past) + len(h.future)
	if h.hasCurrent {
		n++
	}
	return n
}

// Limit sets how many undo states are kept (default 100). Excess oldest
// states are dropped.
func (h *History[T]) Limit(n int) {
	if n <= 0 {
		return
	}
	h.limit = n
	if len(h.past) > n {
		h.past = h.past[len(h.past)-n:]
	}
}

// Clear drops every state.
func (h *History[T]) Clear() {
	var zero T
	h.past = nil
	h.future = nil
	h.current = zero
	h.hasCurrent = false
}

// HistoryBar renders undo/redo icon buttons driven by a History (the kit
// history bar). Buttons are disabled (muted, inert) when the corresponding
// stack is empty.
type HistoryBar[T any] struct {
	h             *History[T]
	onStateChange func(state T, w *gpui.Window)
	root          *elements.Div
}

// NewHistoryBar creates an undo/redo bar bound to the given history.
func NewHistoryBar[T any](h *History[T]) *HistoryBar[T] { return &HistoryBar[T]{h: h} }

// OnStateChange registers the handler fired after every Undo/Redo with the
// restored state.
func (b *HistoryBar[T]) OnStateChange(f func(state T, w *gpui.Window)) *HistoryBar[T] {
	b.onStateChange = f
	return b
}

// ElementID implements gpui.Element.
func (b *HistoryBar[T]) ElementID() gpui.ElementId {
	if b.root == nil {
		return gpui.ElementId{}
	}
	return b.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (b *HistoryBar[T]) RequestLayout(w *gpui.Window) { b.root = mountRoot(b.build(w), w) }

// Prepaint implements gpui.Element.
func (b *HistoryBar[T]) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(b.root, w, bounds)
}

// Paint implements gpui.Element.
func (b *HistoryBar[T]) Paint(w *gpui.Window) { b.root.Paint(w) }

func (b *HistoryBar[T]) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("history-bar", nil))
	st := root.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGap(def(2))

	if b.h == nil {
		return root
	}

	undo := historyIconButton(w, icons.IconUndo, b.h.CanUndo(), func(w *gpui.Window) {
		if state, ok := b.h.Undo(); ok && b.onStateChange != nil {
			b.onStateChange(state, w)
		}
		w.Refresh()
	})
	root.Child(undo)

	redo := historyIconButton(w, icons.IconRedo, b.h.CanRedo(), func(w *gpui.Window) {
		if state, ok := b.h.Redo(); ok && b.onStateChange != nil {
			b.onStateChange(state, w)
		}
		w.Refresh()
	})
	root.Child(redo)
	return root
}

// historyIconButton renders a small ghost icon button: enabled buttons show a
// hover surface and fire onClick; disabled ones are muted and inert.
func historyIconButton(w *gpui.Window, name icons.IconName, enabled bool, onClick func(w *gpui.Window)) *elements.Div {
	t := themed(w)
	btn := elements.NewDiv()
	btn.ID(idFor("history-button", string(name)))
	st := btn.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.Rounded(abs(6))
	btn.Size(px(26), px(26))
	if enabled {
		st.CursorPointer()
		st.TextColor(t.Foreground)
		btn.Hover(func(h *style.StyleRefinement) {
			h.BgColor(t.SecondaryBackground)
		})
		if onClick != nil {
			btn.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) { onClick(win) })
		}
		btn.Child(icons.Svg(name, 15, t.Foreground))
	} else {
		st.TextColor(t.MutedForeground)
		btn.Child(icons.Svg(name, 15, t.MutedForeground))
	}
	return btn
}
