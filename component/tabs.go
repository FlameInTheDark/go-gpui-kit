package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Tab variants accepted by Tabs.Variant.
const (
	// TabsLine underlines the active tab (default, the kit Underline).
	TabsLine = "line"
	// TabsOutline draws every tab as a bordered pill; the active one uses
	// the primary border and foreground.
	TabsOutline = "outline"
	// TabsSegmented renders the bar as a pill container with the active
	// tab filled (segmented control).
	TabsSegmented = "segmented"
	// TabsPills renders every tab as a rounded chip; the active one is
	// filled with the primary accent.
	TabsPills = "pills"
)

// Tab describes one tab of the Tabs component (the kit tab).
type Tab struct {
	// ID is the stable identity used for activation and callbacks.
	ID string
	// Label is the tab caption.
	Label string
	// Icon is an optional lucide icon name rendered before the label.
	Icon string
	// Closable renders a close (x) button that fires OnClose.
	Closable bool
	// Disabled tabs are grayed out and cannot be activated.
	Disabled bool
	// Badge is an optional short counter rendered as a chip.
	Badge string
}

// Tabs renders a tab bar plus a per-tab content area (the kit tabs).
type Tabs struct {
	tabs      []Tab
	activeID  string
	content   func(id string) gpui.Element
	onChange  func(id string, w *gpui.Window)
	onClose   func(id string, w *gpui.Window)
	variant   string
	size      Size
	fullWidth bool
	root      *elements.Div
}

// NewTabs creates a Tabs component; the first tab starts active.
func NewTabs(tabs []Tab) *Tabs {
	t := &Tabs{tabs: tabs, variant: TabsLine, size: SizeMd}
	if len(tabs) > 0 {
		t.activeID = tabs[0].ID
	}
	return t
}

// ActiveID selects the tab with the given id (fluent form of SetActive).
func (t *Tabs) ActiveID(id string) *Tabs { t.activeID = id; return t }

// Active returns the id of the currently active tab.
func (t *Tabs) Active() string { return t.resolveActive() }

// SetActive activates the tab with the given id.
func (t *Tabs) SetActive(id string) { t.activeID = id }

// OnChange registers the handler fired after the active tab changes.
func (t *Tabs) OnChange(f func(id string, w *gpui.Window)) *Tabs { t.onChange = f; return t }

// OnClose registers the handler fired when a tab's close button is clicked.
func (t *Tabs) OnClose(f func(id string, w *gpui.Window)) *Tabs { t.onClose = f; return t }

// Content registers the builder producing the body for the active tab id.
func (t *Tabs) Content(b func(id string) gpui.Element) *Tabs { t.content = b; return t }

// Variant switches the tab bar style: TabsLine, TabsOutline, TabsSegmented
// or TabsPills. Unknown values keep the current variant.
func (t *Tabs) Variant(v string) *Tabs {
	switch v {
	case TabsLine, TabsOutline, TabsSegmented, TabsPills:
		t.variant = v
	}
	return t
}

// Size sets the size step of the tab bar.
func (t *Tabs) Size(s Size) *Tabs { t.size = s; return t }

// FullWidth makes the tabs stretch evenly across the bar.
func (t *Tabs) FullWidth() *Tabs { t.fullWidth = true; return t }

// resolveActive returns the effective active tab id: the configured one when
// it still exists, otherwise the first enabled tab.
func (t *Tabs) resolveActive() string {
	if t.activeID != "" {
		for _, tab := range t.tabs {
			if tab.ID == t.activeID {
				return tab.ID
			}
		}
	}
	for _, tab := range t.tabs {
		if !tab.Disabled && tab.ID != "" {
			return tab.ID
		}
	}
	if len(t.tabs) > 0 {
		return t.tabs[0].ID
	}
	return ""
}

// ElementID implements gpui.Element.
func (t *Tabs) ElementID() gpui.ElementId {
	if t.root == nil {
		return gpui.ElementId{}
	}
	return t.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (t *Tabs) RequestLayout(w *gpui.Window) { t.root = mountRoot(t.build(w), w) }

// Prepaint implements gpui.Element.
func (t *Tabs) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(t.root, w, bounds)
}

// Paint implements gpui.Element.
func (t *Tabs) Paint(w *gpui.Window) { t.root.Paint(w) }

// tabHeight returns the tab height for the active variant (the kit uses a
// taller bar for the underline variant).
func (t *Tabs) tabHeight() float32 {
	line := t.variant == TabsLine
	switch t.size {
	case SizeXs:
		if line {
			return 26
		}
		return 20
	case SizeSm:
		if line {
			return 30
		}
		return 24
	case SizeLg, SizeXl:
		if line {
			return 44
		}
		return 36
	default:
		if line {
			return 36
		}
		return 32
	}
}

// tabPaddingX returns the tab's horizontal content padding; underline tabs
// rely on the bar gap instead.
func (t *Tabs) tabPaddingX() float32 {
	if t.variant == TabsLine {
		return 0
	}
	switch t.size {
	case SizeXs:
		return 8
	case SizeSm:
		return 10
	case SizeLg, SizeXl:
		return 16
	default:
		return 12
	}
}

// tabGap returns the gap between tabs for the active variant.
func (t *Tabs) tabGap() float32 {
	switch t.variant {
	case TabsLine:
		switch t.size {
		case SizeXs:
			return 10
		case SizeSm:
			return 12
		case SizeLg, SizeXl:
			return 20
		default:
			return 16
		}
	case TabsPills, TabsSegmented:
		if t.variant == TabsSegmented {
			return 2
		}
		return 4
	default: // outline
		switch t.size {
		case SizeXs, SizeSm:
			return 8
		case SizeLg, SizeXl:
			return 16
		default:
			return 12
		}
	}
}

// tabBarRadius returns the segmented bar corner radius.
func (t *Tabs) tabBarRadius(th *theme.Theme) float32 {
	switch t.size {
	case SizeXs, SizeSm:
		return th.Radius
	default:
		return th.RadiusLg
	}
}

// tabRadius returns the tab's own corner radius per variant.
func (t *Tabs) tabRadius(th *theme.Theme) float32 {
	switch t.variant {
	case TabsOutline, TabsPills:
		return 9999 // rounded-full
	case TabsSegmented:
		r := t.tabBarRadius(th) - 2
		if r < 0 {
			r = 0
		}
		return r
	default:
		return 0
	}
}

func (t *Tabs) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	active := t.resolveActive()

	root := elements.NewDiv()
	root.ID(idFor("tabs", nil))
	st := root.StyleRef()
	st.FlexCol()
	st.W_Full()
	st.TextColor(th.Foreground)

	bar := elements.NewDiv()
	bar.ID(idFor("tab-bar", nil))
	bst := bar.StyleRef()
	bst.Flex()
	bst.ItemsCenter()
	bst.SetGap(def(t.tabGap()))

	switch t.variant {
	case TabsSegmented:
		// One inline pill container; the bar hugs its tabs.
		bst.SelfStart()
		bst.BgColor(th.TabBarSegmentedBackground)
		bst.Rounded(abs(t.tabBarRadius(th)))
		padX := float32(4)
		switch t.size {
		case SizeXs:
			padX = 2
		case SizeSm:
			padX = 3
		}
		bst.Px(def(padX))

	case TabsPills:
		bst.SelfStart()
	default: // line / outline
	}

	for _, tab := range t.tabs {
		bar.Child(t.buildTab(tab, tab.ID == active && tab.ID != "", th, w))
	}
	root.Child(bar)

	if t.content != nil && active != "" {
		if body := t.content(active); body != nil {
			wrap := elements.NewDiv()
			wrap.ID(idFor("tab-content", active))
			wst := wrap.StyleRef()
			wst.FlexCol()
			wst.W_Full()
			wst.Flex1()
			wst.Pt(def(8))
			wrap.Child(body)
			root.Child(wrap)
		}
	}
	return root
}

// tabInnerHeight returns the inner content height of a segmented tab; the
// active segment is inset from the bar on every side.
func (t *Tabs) tabInnerHeight() float32 {
	switch t.size {
	case SizeXs:
		return 16
	case SizeSm:
		return 18
	case SizeLg, SizeXl:
		return 28
	default:
		return 24
	}
}

func (t *Tabs) buildTab(tab Tab, isActive bool, th *theme.Theme, w *gpui.Window) *elements.Div {
	item := elements.NewDiv()
	item.ID(idFor("tab", tab.ID))
	ist := item.StyleRef()
	ist.Flex()
	ist.ItemsCenter()
	ist.H(px(t.tabHeight()))
	ist.CursorPointer()
	if t.fullWidth {
		ist.Flex1()
	}

	// row carries the painted surface: background, border and padding. For
	// segmented tabs it is inset vertically inside the bar, matching the
	// sliding indicator.
	row := elements.NewDiv()
	row.ID(idFor("tab-content", tab.ID))
	rst := row.StyleRef()
	rst.Flex()
	rst.ItemsCenter()
	rst.SetGap(def(6))
	rst.H(px(t.tabHeight()))
	if t.variant == TabsSegmented {
		rst.H(px(t.tabInnerHeight()))
	}
	rst.Px(def(t.tabPaddingX()))
	if t.fullWidth {
		rst.Flex1()
		rst.JustifyCenter()
	}

	fg := th.TabForeground
	switch t.variant {
	case TabsOutline:
		rst.Rounded(abs(t.tabRadius(th)))
		rst.SetBorderColor(th.Border)
		rst.Border(abs(1))
		if isActive {
			rst.SetBorderColor(th.PrimaryBackground)
			fg = th.PrimaryBackground
		} else if !tab.Disabled {
			row.Hover(func(hs *style.StyleRefinement) {
				hs.BgColor(th.SecondaryHover)
				hs.SetBorderColor(th.Border)
			})
		}
	case TabsPills:
		rst.Rounded(abs(t.tabRadius(th)))
		if isActive {
			rst.BgColor(th.PrimaryBackground)
			fg = th.PrimaryForeground
		} else {
			fg = th.Foreground
			if !tab.Disabled {
				row.Hover(func(hs *style.StyleRefinement) { hs.BgColor(th.SecondaryBackground) })
			}
		}
	case TabsSegmented:
		rst.Rounded(abs(t.tabRadius(th)))
		if isActive {
			// The active segment sits on the page surface with a raised
			// shadow (paints it as the sliding indicator).
			rst.BgColor(th.Background)
			ink := gc.HSLA(0, 0, 0, 0.1)
			rst.Shadow([]style.BoxShadow{
				style.NewBoxShadow(0, 1, ink).WithBlurRadius(1.5),
				style.NewBoxShadow(0, 1, ink).WithBlurRadius(1).WithSpreadRadius(-1),
			})
			fg = th.TabActiveForeground
		}
	default: // line
		if isActive {
			rst.SetBorderColor(th.PrimaryBackground)
			rst.BorderB(abs(2))
			fg = th.TabActiveForeground
		}
	}
	if tab.Disabled {
		fg = th.MutedForeground
		ist.CursorNotAllowed()
		if t.variant == TabsPills && isActive {
			rst.BgColor(th.PrimaryBackground.Opacity(0.5))
			fg = th.PrimaryForeground.Opacity(0.5)
		}
		if t.variant == TabsOutline && isActive {
			rst.SetBorderColor(th.PrimaryBackground)
		}
	}
	rst.TextColor(fg)

	if tab.Icon != "" {
		row.Child(icons.Svg(icons.IconName(tab.Icon), t.size.iconSize(), fg))
	}
	row.Child(navKitText(tab.Label, fg, t.size.fontSize(), 0))
	if tab.Badge != "" {
		row.Child(tabsBadge(tab.Badge, th, t.size))
	}
	if tab.Closable {
		row.Child(tabsCloseButton(tab.ID, th, t.size.iconSize(), t.onClose))
	}
	item.Child(row)
	if !tab.Disabled && tab.ID != "" {
		id := tab.ID
		item.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			t.activeID = id
			if t.onChange != nil {
				t.onChange(id, w)
			}
			w.Refresh()
		})
	}
	return item
}

func tabsBadge(text string, th *theme.Theme, size Size) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("tab-badge", text))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.BgColor(th.MutedBackground)
	st.Rounded(abs(size.radius()))
	st.Px(def(5))
	st.Py(def(1))
	fs := size.fontSize() - 3
	if fs < 9 {
		fs = 9
	}
	st.TextColor(th.MutedForeground)
	d.Child(navKitText(text, th.MutedForeground, fs, 500))
	return d
}

func tabsCloseButton(id string, th *theme.Theme, iconSize float32, onClose func(id string, w *gpui.Window)) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("tab-close", id))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	d.Size(px(iconSize), px(iconSize))
	st.Rounded(abs(3))
	st.CursorPointer()
	d.Hover(func(hs *style.StyleRefinement) { hs.BgColor(th.MutedBackground) })
	d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		if onClose != nil {
			onClose(id, w)
		}
		w.Refresh()
	})
	sz := iconSize - 4
	if sz < 10 {
		sz = 10
	}
	d.Child(icons.Svg(icons.IconX, sz, th.MutedForeground))
	return d
}

// navKitText renders a text div with explicit color, font size and an
// optional font weight (0 keeps the default weight). Text inherits the
// styling from its parent div, so hover overrides on the parent apply.
func navKitText(s string, c gc.Hsla, size float32, weight int) *elements.Div {
	d := elements.NewDiv()
	st := d.StyleRef()
	st.TextColor(c)
	st.TextSize(geometry.PixelsLength(geometry.Px(size)))
	if weight > 0 {
		st.FontWeight(font.FontWeight(weight))
	}
	d.Child(elements.NewText(s))
	return d
}
