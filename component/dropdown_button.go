package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// DropdownItem is one row of a DropdownButton popup menu.
type DropdownItem struct {
	// Label is the row text.
	Label string
	// Icon is an optional lucide icon name rendered before the label.
	Icon string
	// OnSelect fires when the row is clicked; the popup closes afterwards.
	OnSelect func(w *gpui.Window)
	// Disabled grays the row out and swallows clicks.
	Disabled bool
	// Separator renders the row as a divider line instead of an entry.
	Separator bool
}

// DropdownButton is a button that opens an anchored popup menu of
// items (the kit DropdownButton). The trigger shows a chevron-down
// affordance unless Icon sets a trigger icon (for example an ellipsis
// "more" button, as in upstream's Button with a dropdown menu).
type DropdownButton struct {
	label        string
	icon         string
	items        []DropdownItem
	variant      ButtonVariant
	size         Size
	disabled     bool
	controlled   bool
	open         bool
	internalOpen bool
	onOpenChange func(open bool, w *gpui.Window)

	anchorEl gpui.Element
	root     *elements.Div
}

// NewDropdownButton creates a DropdownButton with the given label.
func NewDropdownButton(label string) *DropdownButton {
	return &DropdownButton{label: label, variant: ButtonSecondary, size: SizeMd}
}

// Label updates the trigger caption, useful when the menu label reflects the
// current selection and is rebuilt every frame.
func (db *DropdownButton) Label(s string) *DropdownButton { db.label = s; return db }

// Icon sets a lucide icon on the trigger, replacing the default
// chevron-down affordance (the upstream icon-button-with-menu shape).
func (db *DropdownButton) Icon(s string) *DropdownButton { db.icon = s; return db }

// Items replaces the popup menu rows.
func (db *DropdownButton) Items(items ...DropdownItem) *DropdownButton {
	db.items = items
	return db
}

// Variant switches the visual variant of the trigger button.
func (db *DropdownButton) Variant(v ButtonVariant) *DropdownButton { db.variant = v; return db }

// Size switches the size step of the trigger button.
func (db *DropdownButton) Size(s Size) *DropdownButton { db.size = s; return db }

// Disabled reports whether the button ignores interaction.
func (db *DropdownButton) Disabled() bool { return db.disabled }

// SetDisabled enables or disables the button and its popup.
func (db *DropdownButton) SetDisabled(v bool) { db.disabled = v }

// Open controls the popup state: when called the popup shows/hides
// according to v instead of the internal toggle state.
func (db *DropdownButton) Open(v bool) *DropdownButton {
	db.controlled = true
	db.open = v
	return db
}

// IsOpen reports whether the popup is currently shown.
func (db *DropdownButton) IsOpen() bool {
	if db.controlled {
		return db.open
	}
	return db.internalOpen
}

// OnOpenChange registers the handler fired whenever the popup opens or
// closes.
func (db *DropdownButton) OnOpenChange(f func(open bool, w *gpui.Window)) *DropdownButton {
	db.onOpenChange = f
	return db
}

// ElementID implements gpui.Element.
func (db *DropdownButton) ElementID() gpui.ElementId {
	if db.root == nil {
		return gpui.ElementId{}
	}
	return db.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (db *DropdownButton) RequestLayout(w *gpui.Window) {
	db.root = db.build(w)
	if db.root == nil {
		return
	}
	// Register the trigger element so the popup's Anchored can resolve its
	// bounds during prepaint (re-registering each frame is expected).
	elements.RegisterAnchor(w, db, db.anchorEl)
	w.RequestLayoutElement(db.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds; a direct root.Prepaint
// call would leave ElementBounds empty and the div would paint nothing.
func (db *DropdownButton) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if db.root == nil {
		return
	}
	if node, ok := w.NodeOf(db.root); ok {
		w.PrepaintElement(db.root, node)
		return
	}
	prepaintRoot(db.root, w, bounds)
}

// Paint implements gpui.Element. The root div paints through its node so it
// resolves the bounds recorded during prepaint.
func (db *DropdownButton) Paint(w *gpui.Window) {
	if db.root == nil {
		return
	}
	w.PaintElement(db.root)
}

func (db *DropdownButton) setOpen(open bool, w *gpui.Window) {
	if db.controlled {
		db.open = open
	} else {
		db.internalOpen = open
	}
	if db.onOpenChange != nil {
		db.onOpenChange(open, w)
	}
	w.Refresh()
}

func (db *DropdownButton) build(w *gpui.Window) *elements.Div {
	btn := NewButton(db.label).
		Variant(db.variant).
		Size(db.size)
	if db.icon != "" {
		btn.Icon(db.icon)
	} else {
		btn.IconRight(icons.IconChevronDown)
	}
	if db.disabled {
		btn.SetDisabled(true)
	}
	btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		if db.disabled {
			return
		}
		db.setOpen(!db.IsOpen(), w)
	})
	db.anchorEl = btn

	d := elements.NewDiv()
	d.ID(idFor("dropdown-button", db.label))
	st := d.StyleRef()
	st.Flex()
	st.FlexCol()
	st.ItemsStart()
	d.Child(btn)
	if db.IsOpen() && len(db.items) > 0 {
		// The popup's top-left corner is pinned just below the trigger: the
		// anchor resolves the trigger's top-left, the offset moves down by
		// the button height.
		d.Child(elements.NewDeferred(elements.NewAnchored(db.popup(w)).
			Anchor(db).
			AnchorCorner(style.AnchorCornerTopLeft).
			Offset(geometry.PointPixels(0, db.size.height()))))
	}
	return d
}

func (db *DropdownButton) popup(w *gpui.Window) *elements.Div {
	t := themed(w)
	p := elements.NewDiv()
	st := p.StyleRef()
	st.Flex()
	st.FlexCol()
	st.MinW(px(160))
	st.Py(def(4))
	st.BgColor(t.PopoverBackground)
	st.SetBorderColor(t.Border)
	st.Border(abs(1))
	st.Rounded(abs(t.RadiusLg))
	st.OverflowHidden()

	for _, it := range db.items {
		if it.Separator {
			sep := elements.NewDiv()
			sep.StyleRef().W_Full()
			sep.StyleRef().H(px(1))
			sep.StyleRef().BgColor(t.Border)
			sep.StyleRef().SetOpacity(0.6)
			p.Child(sep)
			continue
		}
		p.Child(db.item(w, it))
	}
	return p
}

func (db *DropdownButton) item(w *gpui.Window, it DropdownItem) *elements.Div {
	t := themed(w)
	fg := t.PopoverForeground
	if it.Disabled {
		fg = t.MutedForeground
	}
	row := elements.NewDiv()
	row.ID(idFor("dropdown-item", it.Label))
	st := row.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.SetGap(def(8))
	st.Px(def(10))
	st.Py(def(6))
	st.Rounded(abs(4))
	st.TextColor(fg)
	if it.Icon != "" {
		row.Child(iconOf(w, it.Icon, 14, fg))
	}
	row.Child(elements.NewText(it.Label))
	if !it.Disabled {
		st.CursorPointer()
		row.Hover(func(h *style.StyleRefinement) { h.BgColor(t.ListHoverBackground) })
		row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			if it.OnSelect != nil {
				it.OnSelect(w)
			}
			db.setOpen(false, w)
		})
	}
	return row
}
