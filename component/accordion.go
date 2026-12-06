package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// AccordionItem is one entry of the Accordion (the kit accordion item).
type AccordionItem struct {
	// ID is the stable identity used for open-state tracking and callbacks.
	ID string
	// Title is the item header caption.
	Title string
	// Icon is an optional leading icon name.
	Icon string
	// Content is the body revealed while the item is open.
	Content gpui.Element
	// Disabled items cannot be toggled.
	Disabled bool
}

// Accordion renders a stack of collapsible items (the kit accordion) as a
// single bordered card, single-open by default with an optional multi-open
// mode.
type Accordion struct {
	items    []AccordionItem
	open     map[string]bool
	multi    bool
	disabled bool
	onToggle func(id string, open bool, w *gpui.Window)
	size     Size
	bordered bool
	root     *elements.Div
}

// NewAccordion creates a bordered Accordion holding the given items, all
// closed.
func NewAccordion(items ...AccordionItem) *Accordion {
	return &Accordion{items: items, open: map[string]bool{}, size: SizeMd, bordered: true}
}

// OpenID opens the item with the given id. In single-open mode it replaces
// the previously open item; in multi-open mode (call MultiOpen first) it adds
// to the open set.
func (a *Accordion) OpenID(id string) *Accordion {
	if a.multi {
		a.open[id] = true
	} else {
		a.open = map[string]bool{id: true}
	}
	return a
}

// MultiOpen enables several items being open at once.
func (a *Accordion) MultiOpen() *Accordion { a.multi = true; return a }

// OnToggle registers the handler fired after an item's open state flips.
func (a *Accordion) OnToggle(f func(id string, open bool, w *gpui.Window)) *Accordion {
	a.onToggle = f
	return a
}

// Size sets the header size step.
func (a *Accordion) Size(s Size) *Accordion { a.size = s; return a }

// Bordered draws the card frame and item separators (the default).
func (a *Accordion) Bordered() *Accordion { a.bordered = true; return a }

// Unbordered removes the card frame and item separators.
func (a *Accordion) Unbordered() *Accordion { a.bordered = false; return a }

// Disabled disables every item.
func (a *Accordion) Disabled() *Accordion { a.disabled = true; return a }

// ElementID implements gpui.Element.
func (a *Accordion) ElementID() gpui.ElementId {
	if a.root == nil {
		return gpui.ElementId{}
	}
	return a.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (a *Accordion) RequestLayout(w *gpui.Window) { a.root = mountRoot(a.build(w), w) }

// Prepaint implements gpui.Element.
func (a *Accordion) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(a.root, w, bounds)
}

// Paint implements gpui.Element.
func (a *Accordion) Paint(w *gpui.Window) { a.root.Paint(w) }

// accordionMetrics returns the trigger and panel padding for a size step
// (accordion py/px table).
func accordionMetrics(s Size) (py, px, textSize float32, gap float32) {
	switch s {
	case SizeXs:
		return 4, 6, 12, 4
	case SizeSm:
		return 6, 8, 14, 4
	case SizeLg, SizeXl:
		return 12, 16, 16, 8
	default:
		return 8, 12, 14, 8
	}
}

func (a *Accordion) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("accordion", nil))
	st := root.StyleRef()
	st.FlexCol()
	st.W_Full()
	st.TextColor(th.Foreground)
	if a.bordered {
		st.SetBorderColor(th.Border)
		st.Border(abs(1))
		st.Rounded(abs(th.RadiusLg))
		st.OverflowHidden()
	}

	for i, item := range a.items {
		root.Child(a.buildItem(item, i, th))
	}
	return root
}

func (a *Accordion) buildItem(item AccordionItem, index int, th *theme.Theme) *elements.Div {
	isOpen := item.ID != "" && a.open[item.ID]
	disabled := a.disabled || item.Disabled
	wrap := elements.NewDiv()
	wrap.ID(idFor("accordion-item", item.ID))
	wst := wrap.StyleRef()
	wst.FlexCol()
	wst.W_Full()
	wst.BgColor(th.AccordionBackground)
	wst.OverflowHidden()
	if a.bordered && index < len(a.items)-1 {
		wst.SetBorderColor(th.Border)
		wst.BorderB(abs(1))
	}

	py, padX, textSize, gap := accordionMetrics(a.size)

	header := elements.NewDiv()
	header.ID(idFor("accordion-header", item.ID))
	hst := header.StyleRef()
	hst.Flex()
	hst.ItemsCenter()
	hst.JustifyBetween()
	hst.SetGap(def(12))
	hst.Py(def(py))
	hst.Px(def(padX))
	hst.TextSize(geometry.PixelsLength(geometry.Px(textSize)))
	hst.FontWeight(font.FontWeight(500))

	titleColor := th.Foreground
	if isOpen {
		titleColor = th.Foreground
	} else {
		titleColor = th.Foreground.Opacity(0.9)
	}
	if disabled {
		titleColor = th.MutedForeground
	}
	hst.TextColor(titleColor)
	if !disabled {
		hst.CursorPointer()
	}

	titleRow := elements.NewDiv()
	tst := titleRow.StyleRef()
	tst.Flex()
	tst.Flex1()
	tst.MinW(px(0))
	tst.ItemsCenter()
	tst.SetGap(def(gap))
	if item.Icon != "" {
		titleRow.Child(icons.Svg(icons.IconName(item.Icon), a.size.iconSize(), th.MutedForeground))
	}
	titleRow.Child(elements.NewText(item.Title))
	header.Child(titleRow)

	chev := icons.Svg(icons.IconChevronDown, a.size.iconSize()-2, th.MutedForeground)
	cs := chev.StyleRef()
	cs.FlexNone()
	if isOpen {
		chev.WithRotation(geometry.Percentage(0.5).ToRadians())
	}
	header.Child(chev)

	if !disabled && item.ID != "" {
		id := item.ID
		header.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			nowOpen := true
			if a.multi {
				nowOpen = !a.open[id]
				a.open[id] = nowOpen
			} else {
				nowOpen = !a.open[id]
				a.open = map[string]bool{}
				if nowOpen {
					a.open[id] = true
				}
			}
			if a.onToggle != nil {
				a.onToggle(id, nowOpen, w)
			}
			w.Refresh()
		})
	}
	wrap.Child(header)

	if isOpen && item.Content != nil {
		body := elements.NewDiv()
		body.ID(idFor("accordion-body", item.ID))
		bst := body.StyleRef()
		bst.FlexCol()
		bst.W_Full()
		bst.Px(def(padX))
		bst.Pb(def(py))
		body.Child(item.Content)
		wrap.Child(body)
	}
	return wrap
}
