package component

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// CommandItem is one runnable entry of the Command palette.
type CommandItem struct {
	// ID is a stable identifier (optional).
	ID string
	// Title is the primary label; matched by the filter.
	Title string
	// Description is the muted secondary line.
	Description string
	// Icon is an optional lucide icon name rendered left of the title.
	Icon string
	// Group names the section header the item belongs to (optional).
	Group string
	// Keywords are extra case-insensitive filter tokens.
	Keywords []string
	// Disabled items render muted and cannot run.
	Disabled bool
	// Separator renders a horizontal rule instead of a row.
	Separator bool
	// Data carries arbitrary caller context.
	Data any
	// OnRun runs when the item is activated; the palette closes first.
	OnRun func(w *gpui.Window)
}

// Command is a command palette (the kit command): a centered modal with a
// search field and grouped, filterable, keyboard-navigable items.
type Command struct {
	items        []CommandItem
	open         bool
	query        string
	selected     int
	placeholder  string
	width        float32
	height       float32
	searchable   bool
	filterable   bool
	highlight    bool
	bordered     bool
	header       gpui.Element
	footer       gpui.Element
	empty        gpui.Element
	focus        gpui.FocusHandle
	onOpenChange func(open bool, w *gpui.Window)
	onQuery      func(q string, w *gpui.Window)
	onSelect     func(it CommandItem, w *gpui.Window)
	onConfirm    func(it CommandItem, w *gpui.Window)
	onCancel     func(w *gpui.Window)

	root *elements.Div
}

// NewCommand creates a closed palette with the given items.
func NewCommand(items []CommandItem) *Command {
	return &Command{
		items:       items,
		placeholder: "Type a command...",
		width:       480,
		height:      320,
		searchable:  true,
		filterable:  true,
		bordered:    true,
		focus:       gpui.NewFocusHandle(),
	}
}

// Open sets the initial open state.
func (c *Command) Open(v bool) *Command { c.open = v; return c }

// IsOpen reports whether the palette is currently open.
func (c *Command) IsOpen() bool { return c.open }

// SetOpen opens or closes the palette (the query and selection reset on
// close); callers refresh the window themselves.
func (c *Command) SetOpen(v bool) {
	c.open = v
	if !v {
		c.query = ""
		c.selected = 0
	}
}

// OnOpenChange registers the open-state change handler.
func (c *Command) OnOpenChange(f func(open bool, w *gpui.Window)) *Command {
	c.onOpenChange = f
	return c
}

// Placeholder sets the empty-query hint (default "Type a command...").
func (c *Command) Placeholder(s string) *Command { c.placeholder = s; return c }

// Width sets the palette width (default 480).
func (c *Command) Width(v float32) *Command { c.width = v; return c }

// Height sets the palette maximum height (default 320).
func (c *Command) Height(v float32) *Command { c.height = v; return c }

// Searchable shows or hides the search field (default true).
func (c *Command) Searchable(v bool) *Command { c.searchable = v; return c }

// Filterable enables query filtering (default true).
func (c *Command) Filterable(v bool) *Command { c.filterable = v; return c }

// HighlightMatches tints the query substring inside item titles.
func (c *Command) HighlightMatches(v bool) *Command { c.highlight = v; return c }

// Bordered shows or hides the panel border (default true).
func (c *Command) Bordered(v bool) *Command { c.bordered = v; return c }

// Header sets a custom element above the search field.
func (c *Command) Header(e gpui.Element) *Command { c.header = e; return c }

// Footer sets a custom element pinned below the result list.
func (c *Command) Footer(e gpui.Element) *Command { c.footer = e; return c }

// Empty sets the element shown when no item matches the query.
func (c *Command) Empty(e gpui.Element) *Command { c.empty = e; return c }

// Separator appends a rule to the item list.
func (c *Command) Separator() *Command {
	c.items = append(c.items, CommandItem{Separator: true})
	return c
}

// Group appends a section caption to the item list.
func (c *Command) Group(title string) *Command {
	c.items = append(c.items, CommandItem{Title: title, Group: title, Disabled: true})
	return c
}

// OnQuery registers the handler fired when the search text changes.
func (c *Command) OnQuery(f func(q string, w *gpui.Window)) *Command {
	c.onQuery = f
	return c
}

// OnSelect registers the handler fired when keyboard/mouse selection moves.
func (c *Command) OnSelect(f func(it CommandItem, w *gpui.Window)) *Command {
	c.onSelect = f
	return c
}

// OnConfirm registers the handler fired before an item runs.
func (c *Command) OnConfirm(f func(it CommandItem, w *gpui.Window)) *Command {
	c.onConfirm = f
	return c
}

// OnCancel registers the handler fired when the palette closes on escape.
func (c *Command) OnCancel(f func(w *gpui.Window)) *Command {
	c.onCancel = f
	return c
}

// setQuery updates the search text, resetting selection and notifying.
func (c *Command) setQuery(q string, w *gpui.Window) {
	c.query = q
	c.selected = 0
	if c.onQuery != nil {
		c.onQuery(q, w)
	}
}

// Query returns the current search text.
func (c *Command) Query() string { return c.query }

// SetQuery replaces the search text and resets the selection.
func (c *Command) SetQuery(q string) { c.query = q; c.selected = 0 }

// FilteredItems returns the items matching the current query (Title and
// Keywords, case-insensitive), in declaration order.
func (c *Command) FilteredItems() []CommandItem {
	q := strings.ToLower(strings.TrimSpace(c.query))
	if !c.filterable || q == "" {
		return append([]CommandItem(nil), c.items...)
	}
	out := make([]CommandItem, 0, len(c.items))
	for _, it := range c.items {
		if it.Separator {
			out = append(out, it)
			continue
		}
		if commandItemMatches(it, q) {
			out = append(out, it)
		}
	}
	return out
}

// commandItemMatches reports whether the item survives the query filter.
func commandItemMatches(it CommandItem, q string) bool {
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(it.Title), q) {
		return true
	}
	for _, k := range it.Keywords {
		if strings.Contains(strings.ToLower(k), q) {
			return true
		}
	}
	return false
}

// ElementID implements gpui.Element.
func (c *Command) ElementID() gpui.ElementId {
	if c.root == nil {
		return gpui.ElementId{}
	}
	return c.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (c *Command) RequestLayout(w *gpui.Window) { c.root = mountRoot(c.build(w), w) }

// Prepaint implements gpui.Element.
func (c *Command) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(c.root, w, bounds)
}

// Paint implements gpui.Element.
func (c *Command) Paint(w *gpui.Window) { c.root.Paint(w) }

// setOpen transitions the open state and fires the change handler.
func (c *Command) setOpen(v bool, w *gpui.Window) {
	if c.open == v {
		return
	}
	c.open = v
	if !v {
		c.query = ""
		c.selected = 0
	}
	if c.onOpenChange != nil {
		c.onOpenChange(v, w)
	}
}

// runItem closes the palette and runs the item.
func (c *Command) runItem(it CommandItem, w *gpui.Window) {
	c.setOpen(false, w)
	if c.onConfirm != nil {
		c.onConfirm(it, w)
	}
	if it.OnRun != nil {
		it.OnRun(w)
	}
	w.Refresh()
}

// moveSelection advances the cursor by delta, skipping separators and
// disabled rows. It reports whether the selection changed.
func (c *Command) moveSelection(delta int) bool {
	items := c.FilteredItems()
	if len(items) == 0 {
		return false
	}
	i := c.selected
	for n := 0; n < len(items); n++ {
		i += delta
		if i < 0 || i >= len(items) {
			return false
		}
		if items[i].Separator || items[i].Disabled {
			continue
		}
		c.selected = i
		return true
	}
	return false
}

func (c *Command) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("command", nil))
	if !c.open {
		return root
	}
	t := themed(w)

	overlay := overlayDim(w)
	ost := overlay.StyleRef()
	ost.Flex()
	ost.ItemsCenter()
	ost.JustifyCenter()
	overlay.Occlude()
	overlay.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) {
		c.setOpen(false, w)
		w.Refresh()
	})
	root.Child(fullWindowOverlay(w, overlay))

	panel := elements.NewDiv()
	panel.ID(idFor("command-panel", nil))
	pst := panel.StyleRef()
	ovlApplySurface(w, panel)
	pst.ShadowMd()
	pst.W(px(c.width))
	pst.MaxH(px(c.height))
	pst.FlexCol()
	pst.OverflowHidden()
	if !c.bordered {
		pst.Border(abs(0))
	}
	panel.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) { w.StopPropagation() })
	overlay.Child(panel)

	if c.header != nil {
		panel.Child(c.header)
	}

	// Search field: a focusable div acting as a minimal inline text input
	// (query text plus caret); keys are handled while it holds focus.
	if c.searchable {
		input := elements.NewDiv()
		ist := input.StyleRef()
		ist.Flex()
		ist.ItemsCenter()
		ist.SetGap(def(8))
		ist.Px(def(12))
		ist.Py(def(10))
		ist.SetBorderColor(t.Border)
		ist.BorderB(abs(1))
		input.TrackFocus(c.focus)
		input.OnKeyDown(c.onKey)
		input.Child(icons.Svg(icons.IconSearch, 14, t.MutedForeground))
		queryRow := elements.NewDiv()
		qSt := queryRow.StyleRef()
		qSt.Flex1()
		qSt.Flex()
		qSt.ItemsCenter()
		qSt.SetGap(def(1))
		if c.query == "" {
			queryRow.Child(labelText(c.placeholder, t.MutedForeground, t.FontSizeSm))
		} else {
			queryRow.Child(labelText(c.query, t.Foreground, t.FontSizeSm))
		}
		caret := elements.NewDiv()
		caret.StyleRef().W(px(1))
		caret.StyleRef().H(px(14))
		caret.StyleRef().BgColor(t.Caret)
		queryRow.Child(caret)
		input.Child(queryRow)
		panel.Child(input)
	} else {
		// Keep key handling alive without a visible search row.
		keys := elements.NewDiv()
		keys.StyleRef().W_Full()
		keys.StyleRef().H(px(0))
		keys.TrackFocus(c.focus)
		keys.OnKeyDown(c.onKey)
		panel.Child(keys)
	}

	// Result list.
	list := elements.NewDiv()
	lst := list.StyleRef()
	lst.FlexCol()
	lst.Flex1()
	lst.Py(def(4))
	lst.OverflowYScroll()
	visible := c.FilteredItems()
	if c.selected >= len(visible) {
		c.selected = len(visible) - 1
	}
	if c.selected < 0 {
		c.selected = 0
	}
	if len(visible) == 0 {
		if c.empty != nil {
			list.Child(c.empty)
		} else {
			empty := elements.NewDiv()
			eSt := empty.StyleRef()
			eSt.Flex()
			eSt.JustifyCenter()
			eSt.Py(def(16))
			empty.Child(labelText("No results found", t.MutedForeground, t.FontSizeSm))
			list.Child(empty)
		}
	} else {
		lastGroup := ""
		for i, it := range visible {
			if it.Separator {
				ruleWrap := elements.NewDiv()
				rwSt := ruleWrap.StyleRef()
				rwSt.Py(def(4))
				rwSt.Px(def(8))
				rule := elements.NewDiv()
				ruleSt := rule.StyleRef()
				ruleSt.W_Full()
				ruleSt.H(px(1))
				ruleSt.BgColor(t.Border)
				ruleWrap.Child(rule)
				list.Child(ruleWrap)
				continue
			}
			if it.Group != "" && it.Group != lastGroup {
				header := elements.NewDiv()
				hSt := header.StyleRef()
				hSt.Px(def(12))
				hSt.Py(def(4))
				header.Child(labelText(it.Group, t.MutedForeground, t.FontSizeXs))
				list.Child(header)
			}
			if it.Group != "" {
				lastGroup = it.Group
			}
			list.Child(c.buildItem(w, it, i == c.selected))
		}
	}
	panel.Child(list)

	if c.footer != nil {
		foot := elements.NewDiv()
		fst := foot.StyleRef()
		fst.Px(def(8))
		fst.Py(def(6))
		fst.SetBorderColor(t.Border)
		fst.BorderT(abs(1))
		foot.Child(c.footer)
		panel.Child(foot)
	}

	// The palette owns keyboard focus while open so typing filters it.
	w.Focus(c.focus)
	return root
}

// buildItem renders one command row.
func (c *Command) buildItem(w *gpui.Window, it CommandItem, selected bool) *elements.Div {
	t := themed(w)
	row := elements.NewDiv()
	row.ID(idFor("command-item", it.ID))
	rst := row.StyleRef()
	rst.Flex()
	rst.ItemsCenter()
	rst.SetGap(def(8))
	rst.Px(def(8))
	rst.Py(def(6))
	rst.Mx(px(4))
	rst.Rounded(abs(t.RadiusSm))
	fg := t.Foreground
	if it.Disabled {
		fg = t.MutedForeground
	} else {
		row.CursorPointer()
		if selected {
			rst.BgColor(t.ListActiveBackground)
		} else {
			row.Hover(func(h *style.StyleRefinement) { h.BgColor(t.MutedBackground) })
		}
	}
	if it.Icon != "" {
		row.Child(icons.Svg(it.Icon, 14, fg))
	}
	textCol := elements.NewDiv()
	tcSt := textCol.StyleRef()
	tcSt.FlexCol()
	tcSt.Flex1()
	tcSt.SetGap(def(1))
	if c.highlight && c.query != "" {
		q := strings.ToLower(strings.TrimSpace(c.query))
		if idx := strings.Index(strings.ToLower(it.Title), q); idx >= 0 && q != "" {
			titleRow := elements.NewDiv()
			titleRow.StyleRef().Flex()
			before := it.Title[:idx]
			match := it.Title[idx : idx+len(q)]
			after := it.Title[idx+len(q):]
			if before != "" {
				titleRow.Child(labelText(before, fg, t.FontSizeSm))
			}
			titleRow.Child(labelText(match, t.PrimaryBackground, t.FontSizeSm))
			if after != "" {
				titleRow.Child(labelText(after, fg, t.FontSizeSm))
			}
			textCol.Child(titleRow)
		} else {
			textCol.Child(labelText(it.Title, fg, t.FontSizeSm))
		}
	} else {
		textCol.Child(labelText(it.Title, fg, t.FontSizeSm))
	}
	if it.Description != "" {
		textCol.Child(labelText(it.Description, t.MutedForeground, t.FontSizeXs))
	}
	row.Child(textCol)
	if !it.Disabled {
		row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			if c.onSelect != nil {
				c.onSelect(it, w)
			}
			c.runItem(it, w)
		})
	}
	return row
}

// onKey handles the palette keyboard model: printable keys append to the
// query, backspace deletes, up/down move the selection, enter runs the
// selected item and escape closes.
func (c *Command) onKey(ev platform.KeyDownEvent, w *gpui.Window) {
	k := ev.Keystroke
	switch k.Key {
	case "escape":
		c.setOpen(false, w)
		if c.onCancel != nil {
			c.onCancel(w)
		}
		w.Refresh()
		return
	case "up":
		if c.moveSelection(-1) {
			if c.onSelect != nil && c.selected < len(c.FilteredItems()) {
				c.onSelect(c.FilteredItems()[c.selected], w)
			}
			w.Refresh()
		}
		return
	case "down":
		if c.moveSelection(1) {
			if c.onSelect != nil && c.selected < len(c.FilteredItems()) {
				c.onSelect(c.FilteredItems()[c.selected], w)
			}
			w.Refresh()
		}
		return
	case "enter", "return":
		visible := c.FilteredItems()
		if c.selected >= 0 && c.selected < len(visible) {
			it := visible[c.selected]
			if !it.Disabled && !it.Separator {
				c.runItem(it, w)
			}
		}
		return
	case "backspace":
		if r := []rune(c.query); len(r) > 0 {
			c.setQuery(string(r[:len(r)-1]), w)
			w.Refresh()
		}
		return
	}
	if k.KeyChar != "" && !k.Modifiers.Control && !k.Modifiers.Alt && !k.Modifiers.Platform {
		c.setQuery(c.query+k.KeyChar, w)
		w.Refresh()
	}
}
