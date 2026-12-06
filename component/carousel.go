package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Carousel is a horizontal paged carousel of child elements. Swiping a
// translated track with scroll gestures is rendered here as the state-based
// equivalent: only the
// current page child is laid out full-width between a pair of chevron page
// buttons, with an optional dot indicator row underneath. Paging is plain
// component state (ix), so Left/Right, the chevrons, the dots and auto
// scroll all drive the same index.
type Carousel struct {
	children []gpui.Element
	loop     bool
	interval int64 // auto-scroll interval in ms; 0 disables
	showDots bool
	onChange func(ix int, w *gpui.Window)
	ix       int

	// autoPrev is the last animation progress seen by the auto-scroll
	// animator; a wrap of the progress value schedules one page advance
	// (autoTick) that the next build applies.
	autoPrev float32
	autoTick bool

	root *elements.Div
}

// NewCarousel creates a Carousel showing the given page children (the first
// page initially, dots enabled).
func NewCarousel(children ...gpui.Element) *Carousel {
	c := &Carousel{showDots: true}
	for _, ch := range children {
		if ch != nil {
			c.children = append(c.children, ch)
		}
	}
	return c
}

// WithLoop wraps navigation past the last/first page.
func (c *Carousel) WithLoop(v bool) *Carousel { c.loop = v; return c }

// AutoScroll advances one page every intervalMS milliseconds (0 or less
// disables auto scrolling). Advances wrap only when WithLoop is on.
func (c *Carousel) AutoScroll(intervalMS int) *Carousel {
	if intervalMS > 0 {
		c.interval = int64(intervalMS)
	} else {
		c.interval = 0
	}
	return c
}

// ShowDots toggles the dot indicator row under the page area.
func (c *Carousel) ShowDots(v bool) *Carousel { c.showDots = v; return c }

// OnChange registers the handler fired after the page index changes (chevron
// click, dot click or auto scroll).
func (c *Carousel) OnChange(f func(ix int, w *gpui.Window)) *Carousel { c.onChange = f; return c }

// ScrollTo selects the page at ix (clamped to the page count).
func (c *Carousel) ScrollTo(ix int) { c.ix = c.clamp(ix) }

// Current returns the current page index.
func (c *Carousel) Current() int { return c.clamp(c.ix) }

// Left moves to the previous page (wraps when WithLoop is on). Like the
// other state setters it does not redraw; call Window.Refresh to apply.
func (c *Carousel) Left() { c.ix = c.clamp(c.ix - 1) }

// Right moves to the next page (wraps when WithLoop is on).
func (c *Carousel) Right() { c.ix = c.clamp(c.ix + 1) }

// clamp projects ix into the page range, honoring the loop mode.
func (c *Carousel) clamp(ix int) int {
	n := len(c.children)
	if n == 0 {
		return 0
	}
	if c.loop {
		return ((ix % n) + n) % n
	}
	if ix < 0 {
		return 0
	}
	if ix >= n {
		return n - 1
	}
	return ix
}

// step moves the index by dir, firing OnChange. The chevron handlers and the
// auto-scroll path go through here.
func (c *Carousel) step(dir int, w *gpui.Window) {
	next := c.clamp(c.ix + dir)
	if next == c.clamp(c.ix) {
		return
	}
	c.ix = next
	if c.onChange != nil {
		c.onChange(c.ix, w)
	}
}

// ElementID implements gpui.Element.
func (c *Carousel) ElementID() gpui.ElementId {
	if c.root == nil {
		return gpui.ElementId{}
	}
	return c.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (c *Carousel) RequestLayout(w *gpui.Window) { c.root = mountRoot(c.build(w), w) }

// Prepaint implements gpui.Element.
func (c *Carousel) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(c.root, w, bounds)
}

// Paint implements gpui.Element.
func (c *Carousel) Paint(w *gpui.Window) { c.root.Paint(w) }

func (c *Carousel) build(w *gpui.Window) *elements.Div {
	// Apply a pending auto-scroll tick (scheduled by the animator of the
	// previous frame) before reading the index.
	if c.autoTick {
		c.autoTick = false
		c.step(1, w)
	}
	c.ix = c.clamp(c.ix)

	t := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("carousel", nil))
	st := root.StyleRef()
	st.Flex()
	st.FlexCol()
	st.W_Full()
	st.SetGap(def(8))

	row := elements.NewDiv()
	row.ID(idFor("carousel-row", nil))
	rst := row.StyleRef()
	rst.Flex()
	rst.ItemsCenter()
	rst.SetGap(def(8))
	rst.W_Full()

	atStart := c.ix <= 0
	atEnd := c.ix >= len(c.children)-1
	left := carouselChevron(icons.IconChevronLeft, atStart && !c.loop, t)
	if !(atStart && !c.loop) {
		left.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			c.step(-1, w)
			w.Refresh()
		})
	}
	row.Child(left)

	page := elements.NewDiv()
	page.ID(idFor("carousel-page", c.ix))
	pst := page.StyleRef()
	pst.Flex1()
	pst.Flex()
	pst.ItemsCenter()
	pst.JustifyCenter()
	pst.OverflowHidden()
	pst.TextColor(t.Foreground)
	if len(c.children) > 0 {
		content := c.children[c.ix]
		if c.interval > 0 && len(c.children) > 1 {
			content = elements.WithAnimation(idFor("carousel-auto", nil),
				elements.NewAnimation(c.interval).WithRepeat(),
				content,
				func(child gpui.Element, progress float32) gpui.Element {
					// A repeating progress wraps 0.99 -> 0.01: schedule one
					// page advance; the next build applies it (firing
					// OnChange outside the animation transform).
					if progress+0.5 < c.autoPrev {
						c.autoTick = true
					}
					c.autoPrev = progress
					holder := elements.NewDiv()
					holder.StyleRef().Flex()
					holder.Child(child)
					return holder
				})
		}
		page.Child(content)
	}
	row.Child(page)

	right := carouselChevron(icons.IconChevronRight, atEnd && !c.loop, t)
	if !(atEnd && !c.loop) {
		right.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			c.step(1, w)
			w.Refresh()
		})
	}
	row.Child(right)
	root.Child(row)

	if c.showDots && len(c.children) > 1 {
		root.Child(c.buildDots(t))
	}
	return root
}

// buildDots renders one 8x8 indicator per page; the active dot is filled
// with the primary color, the others stay muted. Clicking a dot jumps to
// that page.
func (c *Carousel) buildDots(t *theme.Theme) *elements.Div {
	row := elements.NewDiv()
	row.ID(idFor("carousel-dots", nil))
	st := row.StyleRef()
	st.Flex()
	st.JustifyCenter()
	st.ItemsCenter()
	st.SetGap(def(6))
	for i := range c.children {
		dot := elements.NewDiv()
		dot.ID(idFor("carousel-dot", i))
		dst := dot.StyleRef()
		dst.SetSize(px(8), px(8))
		dst.Rounded_Full()
		if i == c.ix {
			dst.BgColor(t.PrimaryBackground)
		} else {
			dst.BgColor(t.MutedForeground.Opacity(0.5))
			index := i
			dot.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				c.ix = c.clamp(index)
				if c.onChange != nil {
					c.onChange(c.ix, w)
				}
				w.Refresh()
			})
		}
		row.Child(dot)
	}
	return row
}

// carouselChevron renders the previous/next page button; a disabled chevron
// is grayed out and inert (the caller skips attaching the handler).
func carouselChevron(icon icons.IconName, disabled bool, t *theme.Theme) *elements.Div {
	d := elements.NewDiv()
	d.ID(idFor("carousel-chevron", string(icon)))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.H(px(32))
	st.MinW(px(32))
	st.Px(def(4))
	st.Rounded(abs(6))
	if disabled {
		st.CursorNotAllowed()
		st.SetOpacity(0.5)
	} else {
		st.CursorPointer()
		d.Hover(func(hs *style.StyleRefinement) { hs.BgColor(t.MutedBackground) })
	}
	d.Child(icons.Svg(icon, 16, t.MutedForeground))
	return d
}
