package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Pagination renders page navigation: previous and next ghost buttons with
// numbered page buttons, ellipsis gaps and an inline menu for hidden pages
// (the kit pagination).
type Pagination struct {
	totalPages   int
	page         int
	onChange     func(page int, w *gpui.Window)
	visiblePages int
	compact      bool
	disabled     bool
	size         Size
	root         *elements.Div
}

// paginationCell is one rendered slot: a page number or an ellipsis gap
// covering the hidden page range [from, to).
type paginationCell struct {
	page     int
	ellipsis bool
	from     int
	to       int
}

// NewPagination creates a Pagination with the given total page count
// (clamped to at least 1), starting at page 1.
func NewPagination(totalPages int) *Pagination {
	if totalPages < 1 {
		totalPages = 1
	}
	return &Pagination{totalPages: totalPages, page: 1, visiblePages: 5, size: SizeMd}
}

// Page selects the current page (1-based, clamped).
func (p *Pagination) Page(v int) *Pagination { p.setPage(v); return p }

// Current returns the current page number (1-based).
func (p *Pagination) Current() int { return p.clampPage(p.page) }

// SetPage sets the current page number (1-based, clamped).
func (p *Pagination) SetPage(v int) { p.setPage(v) }

// OnChange registers the handler fired after the page changes.
func (p *Pagination) OnChange(f func(page int, w *gpui.Window)) *Pagination {
	p.onChange = f
	return p
}

// VisiblePages sets the maximum number of page buttons (minimum 5, default
// 5).
func (p *Pagination) VisiblePages(n int) *Pagination {
	if n < 5 {
		n = 5
	}
	p.visiblePages = n
	return p
}

// SiblingCount sets how many page numbers render on each side of the current
// page. It is an alias for the equivalent VisiblePages window.
func (p *Pagination) SiblingCount(v int) *Pagination {
	if v < 0 {
		v = 0
	}
	p.visiblePages = v*2 + 3
	if p.visiblePages < 5 {
		p.visiblePages = 5
	}
	return p
}

// Compact hides the page numbers and shows only the previous/next buttons.
func (p *Pagination) Compact() *Pagination { p.compact = true; return p }

// Disabled disables every control.
func (p *Pagination) Disabled() *Pagination { p.disabled = true; return p }

// Size sets the button size step.
func (p *Pagination) Size(s Size) *Pagination { p.size = s; return p }

func (p *Pagination) setPage(v int) { p.page = p.clampPage(v) }

func (p *Pagination) clampPage(v int) int {
	if v < 1 {
		v = 1
	}
	if v > p.totalPages {
		v = p.totalPages
	}
	return v
}

// paginationItems computes the visible destinations, mirroring the
// PaginationState.items algorithm: first, last, a symmetric window around
// the current page and ellipsis gaps for the hidden ranges.
func paginationItems(current, total, maxVisible int) []paginationCell {
	if total <= 1 {
		return nil
	}
	if maxVisible < 5 {
		maxVisible = 5
	}
	if total <= maxVisible {
		cells := make([]paginationCell, 0, total)
		for page := 1; page <= total; page++ {
			cells = append(cells, paginationCell{page: page})
		}
		return cells
	}
	pages := []paginationCell{{page: 1}}
	side := (maxVisible - 3) / 2
	start := 0
	switch {
	case current <= side+1:
		start = 2
	case current > total-side-1:
		start = total - side - 1
	default:
		start = current - side
	}
	if start > 2 {
		pages = append(pages, paginationCell{ellipsis: true, from: 2, to: start})
	}
	end := 0
	switch {
	case current >= total-side:
		end = total - 1
	case current <= side+1:
		end = side + 2
	default:
		end = current + side
	}
	for page := start; page <= end; page++ {
		pages = append(pages, paginationCell{page: page})
	}
	if end < total-1 {
		pages = append(pages, paginationCell{ellipsis: true, from: end + 1, to: total})
	}
	pages = append(pages, paginationCell{page: total})
	return pages
}

// paginationEllipsisMenu bounds the pages listed by an ellipsis menu to the
// hidden pages closest to the current one (MAX_ELLIPSIS_MENU_PAGES).
func paginationEllipsisMenu(from, to, current int) []int {
	const maxPages = 100
	if to-from <= maxPages {
		out := make([]int, 0, to-from)
		for i := from; i < to; i++ {
			out = append(out, i)
		}
		return out
	}
	if from > current {
		to = from + maxPages
	} else {
		from = to - maxPages
	}
	out := make([]int, 0, to-from)
	for i := from; i < to; i++ {
		out = append(out, i)
	}
	return out
}

// ElementID implements gpui.Element.
func (p *Pagination) ElementID() gpui.ElementId {
	if p.root == nil {
		return gpui.ElementId{}
	}
	return p.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (p *Pagination) RequestLayout(w *gpui.Window) { p.root = mountRoot(p.build(w), w) }

// Prepaint implements gpui.Element.
func (p *Pagination) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(p.root, w, bounds)
}

// Paint implements gpui.Element.
func (p *Pagination) Paint(w *gpui.Window) { p.root.Paint(w) }

func (p *Pagination) goTo(page int, w *gpui.Window) {
	if p.disabled || page == p.clampPage(p.page) {
		return
	}
	p.setPage(page)
	if p.onChange != nil {
		p.onChange(page, w)
	}
	w.Refresh()
}

func (p *Pagination) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	current := p.clampPage(p.page)
	d := elements.NewDiv()
	d.ID(idFor("pagination", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.Px(def(8))
	st.Py(def(8))
	st.SetGap(def(4))
	st.TextColor(th.MutedForeground)

	prev := NewButton("").Variant(ButtonGhost).Size(p.size).Compact().
		Icon(string(icons.IconChevronLeft)).Label("Previous").
		Tooltip("Previous").ID(idFor("page-prev", nil))
	if p.compact {
		prev = NewButton("").Variant(ButtonGhost).Size(p.size).Compact().
			Icon(string(icons.IconChevronLeft)).Tooltip("Previous").ID(idFor("page-prev", nil))
	}
	if current <= 1 || p.disabled {
		prev.SetDisabled(true)
	} else {
		target := current - 1
		prev.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { p.goTo(target, w) })
	}
	d.Child(prev)

	if !p.compact {
		for _, cell := range paginationItems(current, p.totalPages, p.visiblePages) {
			if cell.ellipsis {
				d.Child(p.buildEllipsis(cell, current, th))
				continue
			}
			btn := NewButton("").Size(p.size).Compact().Label(strconvInt(cell.page)).
				ID(idFor("page-btn", cell.page))
			if cell.page == current {
				btn.Variant(ButtonOutline)
			} else {
				btn.Variant(ButtonGhost)
				if !p.disabled {
					page := cell.page
					btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { p.goTo(page, w) })
				}
			}
			if p.disabled {
				btn.SetDisabled(true)
			}
			d.Child(btn)
		}
	}

	next := NewButton("").Variant(ButtonGhost).Size(p.size).Compact().
		IconRight(string(icons.IconChevronRight)).Label("Next").
		Tooltip("Next").ID(idFor("page-next", nil))
	if p.compact {
		next = NewButton("").Variant(ButtonGhost).Size(p.size).Compact().
			Icon(string(icons.IconChevronRight)).Tooltip("Next").ID(idFor("page-next", nil))
	}
	if current >= p.totalPages || p.disabled {
		next.SetDisabled(true)
	} else {
		target := current + 1
		next.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { p.goTo(target, w) })
	}
	d.Child(next)
	return d
}

// buildEllipsis renders the ghost ellipsis button and its hidden-page menu.
func (p *Pagination) buildEllipsis(cell paginationCell, current int, th *theme.Theme) gpui.Element {
	trigger := NewButton("").Variant(ButtonGhost).Size(p.size).Compact().
		Icon(string(icons.IconEllipsis)).ID(idFor("page-ellipsis", cell.from))
	if p.disabled {
		trigger.SetDisabled(true)
	}

	list := elements.NewDiv()
	list.StyleRef().FlexCol()
	list.StyleRef().MinW(px(55))
	list.StyleRef().MaxH(px(240))
	list.StyleRef().Py(def(4))
	for _, page := range paginationEllipsisMenu(cell.from, cell.to, current) {
		row := NewButton("").Variant(ButtonGhost).Size(p.size).
			Label(strconvInt(page)).ID(idFor("page-ellipsis-item", page))
		if page == current {
			row.Variant(ButtonOutline)
		} else {
			target := page
			row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { p.goTo(target, w) })
		}
		list.Child(row)
	}

	pop := NewPopover(trigger, list).Placement("bottom").Offset(4)
	return pop
}
