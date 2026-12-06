package component

import (
	"math"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Rating renders a row of star icons (the kit rating). Fractional values
// round to the nearest whole star; clicking a star sets the value to its
// index (clicking the current top star steps it back down). Icons render
// in the theme Yellow when active and MutedForeground when empty.
type Rating struct {
	max      int
	value    float32
	hovered  int
	readonly bool
	size     Size
	icon     string
	onChange func(v float32, w *gpui.Window)

	root *elements.Div
}

// NewRating creates a rating with max stars (max <= 0 selects 5).
func NewRating(max int) *Rating {
	if max <= 0 {
		max = 5
	}
	return &Rating{max: max, size: SizeMd, icon: icons.IconStar}
}

// Value sets the rating value (0..max, fractional values allowed).
func (r *Rating) Value(v float32) *Rating { r.SetValue(v); return r }

// Number reports the current rating value.
func (r *Rating) Number() float32 { return r.value }

// SetValue sets the rating value (clamped to 0..max).
func (r *Rating) SetValue(v float32) {
	if v < 0 {
		v = 0
	}
	if v > float32(r.max) {
		v = float32(r.max)
	}
	r.value = v
}

// OnChange registers the handler fired with the new value after a click.
func (r *Rating) OnChange(f func(v float32, w *gpui.Window)) *Rating { r.onChange = f; return r }

// ReadOnly disables pointer interaction while keeping the full colors.
func (r *Rating) ReadOnly() *Rating { r.readonly = true; return r }

// Disabled implements Disableable.
func (r *Rating) Disabled() bool { return r.readonly }

// SetDisabled implements Disableable.
func (r *Rating) SetDisabled(v bool) { r.readonly = v }

// Size switches the size step (icon size).
func (r *Rating) Size(s Size) *Rating { r.size = s; return r }

// Icon switches the icon (default icons.IconStar; e.g. icons.IconHeart).
func (r *Rating) Icon(name string) *Rating {
	if name == "" {
		name = icons.IconStar
	}
	r.icon = name
	return r
}

// ElementID implements gpui.Element.
func (r *Rating) ElementID() gpui.ElementId {
	if r.root == nil {
		return gpui.ElementId{}
	}
	return r.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (r *Rating) RequestLayout(w *gpui.Window) { r.root = mountRoot(r.build(w), w) }

// Prepaint implements gpui.Element.
func (r *Rating) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(r.root, w, bounds)
}

// Paint implements gpui.Element.
func (r *Rating) Paint(w *gpui.Window) { r.root.Paint(w) }

// filledIconName maps an outline icon to its filled counterpart where the
// icon set provides one (currently the star).
func filledIconName(name string) string {
	if name == icons.IconStar {
		return icons.IconStarFill
	}
	return name
}

func (r *Rating) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d := elements.NewDiv()
	d.ID(idFor("rating", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()

	activeCount := int(math.Round(float64(r.value)))
	if activeCount > r.max {
		activeCount = r.max
	}
	if activeCount < 0 {
		activeCount = 0
	}

	if !r.readonly {
		d.OnHover(func(hovered bool, w *gpui.Window) {
			if !hovered && r.hovered != 0 {
				r.hovered = 0
				w.Refresh()
			}
		})
	}

	for i := 1; i <= r.max; i++ {
		index := i
		star := elements.NewDiv()
		star.ID(idFor("rating-star", index))
		sst := star.StyleRef()
		sst.FlexNone()
		sst.P_1()
		sst.Flex()
		sst.ItemsCenter()
		filled := index <= activeCount
		hovered := index <= r.hovered
		color := t.MutedForeground
		if filled || hovered {
			color = t.Yellow
		}
		name := r.icon
		if filled || hovered {
			name = filledIconName(r.icon)
		}
		if (filled || hovered) && name == icons.IconStarFill {
			star.Child(icons.SvgFilled(name, r.size.iconSize(), color))
		} else {
			star.Child(icons.Svg(name, r.size.iconSize(), color))
		}
		if !r.readonly {
			sst.CursorPointer()
			star.OnHover(func(over bool, w *gpui.Window) {
				target := 0
				if over {
					target = index
				}
				if r.hovered != target {
					r.hovered = target
					w.Refresh()
				}
			})
			star.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
				var next float32
				if float32(index) <= r.value {
					next = float32(index) - 1
				} else {
					next = float32(index)
				}
				if next != r.value {
					r.value = next
					if r.onChange != nil {
						r.onChange(next, w)
					}
				}
				w.Refresh()
			})
		}
		d.Child(star)
	}
	return d
}
