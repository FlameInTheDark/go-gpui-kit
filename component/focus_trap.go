package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// FocusTrap keeps Tab focus cycling inside its content (the kit
// focus_trap): while active, the container is focusable and intercepts
// Tab/Shift+Tab to move focus with FocusNext/FocusPrev, and Escape fires the
// OnEscape handler instead of bubbling further.
type FocusTrap struct {
	content  gpui.Element
	active   bool
	onEscape func(w *gpui.Window)
	handle   gpui.FocusHandle
	root     *elements.Div
}

// NewFocusTrap wraps the given content in a focus trap container.
func NewFocusTrap(content gpui.Element) *FocusTrap {
	return &FocusTrap{content: content, active: true, handle: gpui.NewFocusHandle()}
}

// Active enables or disables the trap (default enabled). While inactive the
// content renders without focus handling.
func (f *FocusTrap) Active(v bool) *FocusTrap { f.active = v; return f }

// OnEscape registers the handler fired when Escape is pressed while the trap
// holds focus.
func (f *FocusTrap) OnEscape(fn func(w *gpui.Window)) *FocusTrap { f.onEscape = fn; return f }

// Focus returns the trap's focus handle so callers can focus the container.
func (f *FocusTrap) Focus() gpui.FocusHandle { return f.handle }

// ElementID implements gpui.Element.
func (f *FocusTrap) ElementID() gpui.ElementId {
	if f.root == nil {
		return gpui.ElementId{}
	}
	return f.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (f *FocusTrap) RequestLayout(w *gpui.Window) { f.root = mountRoot(f.build(w), w) }

// Prepaint implements gpui.Element.
func (f *FocusTrap) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(f.root, w, bounds)
}

// Paint implements gpui.Element.
func (f *FocusTrap) Paint(w *gpui.Window) { f.root.Paint(w) }

func (f *FocusTrap) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("focus-trap", nil))
	st := root.StyleRef()
	st.FlexCol()
	st.MinW_0()
	root.KeyContext("focus-trap")

	if !f.active {
		if f.content != nil {
			root.Child(f.content)
		}
		return root
	}

	root.TrackFocus(f.handle)
	root.OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) {
		keystroke := ev.Keystroke
		if keystroke.Modifiers.Shift && keystroke.Key == "tab" {
			w.FocusPrev()
			w.StopPropagation()
			return
		}
		switch keystroke.Key {
		case "tab":
			w.FocusNext()
			w.StopPropagation()
		case "escape":
			if f.onEscape != nil {
				f.onEscape(w)
			}
			w.StopPropagation()
		}
	})
	if f.content != nil {
		root.Child(f.content)
	}
	return root
}
