package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Skeleton is a static loading placeholder block (the kit skeleton): gray
// blocks hinting at the shape of incoming content.
type Skeleton struct {
	width     float32 // 0 = full width
	height    float32
	rounded   bool
	circle    bool
	lines     int
	secondary bool

	lastPaintMS int64
	root        *elements.Div
}

// NewSkeleton creates a full-width, 16px tall placeholder block (no
// rounding, matching the kit; call Rounded for rounded corners).
func NewSkeleton() *Skeleton { return &Skeleton{height: 16} }

// Secondary draws the block with the muted secondary fill.
func (s *Skeleton) Secondary() *Skeleton { s.secondary = true; return s }

// Width sets an explicit block width (0 stretches to the parent).
func (s *Skeleton) Width(v float32) *Skeleton { s.width = v; return s }

// Height sets the block height (default 16).
func (s *Skeleton) Height(v float32) *Skeleton { s.height = v; return s }

// Rounded controls the small corner rounding (off by default).
func (s *Skeleton) Rounded(v bool) *Skeleton { s.rounded = v; return s }

// Circle switches the block to a rounded-full square (the side length comes
// from Width, falling back to Height).
func (s *Skeleton) Circle() *Skeleton { s.circle = true; return s }

// Lines switches the placeholder to n stacked lines; the last line is
// rendered at 60% width.
func (s *Skeleton) Lines(n int) *Skeleton { s.lines = n; return s }

// ElementID implements gpui.Element.
func (s *Skeleton) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Skeleton) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Skeleton) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Skeleton) Paint(w *gpui.Window) { s.root.Paint(w) }

// block builds one gray line of the placeholder.
func (s *Skeleton) block(w *gpui.Window, width float32, last bool) *elements.Div {
	t := themed(w)
	b := elements.NewDiv()
	b.ID(idFor("skeleton-block", nil))
	bst := b.StyleRef()
	bst.H(px(s.height))
	if s.circle {
		side := s.width
		if side <= 0 {
			side = s.height
		}
		bst.SetSizeUniform(px(side))
		bst.Rounded_Full()
	} else {
		if last && s.lines > 1 {
			// The trailing line of a Lines group renders at 60% width.
			bst.W(px(width * 0.6))
		} else if width > 0 {
			bst.W(px(width))
		} else {
			bst.W_Full()
		}
		if s.rounded {
			bst.Rounded(abs(t.RadiusMd))
		}
	}
	bst.BgColor(t.SkeletonBackground)
	if s.secondary {
		bst.BgColor(t.SkeletonBackground.Opacity(0.5))
	}
	return b
}

// pulse wraps a skeleton block in the 1→0.5 opacity breathing animation
// (2s, bouncing ease-in-out, matching the kit).
func (s *Skeleton) pulse(w *gpui.Window, block *elements.Div, index int) gpui.Element {
	anim := elements.NewAnimation(2000).WithRepeat().WithEasing(elements.Bounce(elements.EaseInOut))
	return elements.WithAnimation(
		idFor("skeleton-pulse", index),
		anim,
		block,
		func(child gpui.Element, frame float32) gpui.Element {
			s.lastPaintMS = w.NowMilliseconds()
			if d, ok := child.(*elements.Div); ok {
				d.StyleRef().SetOpacity(1 - 0.5*frame)
			}
			return child
		},
	)
}

func (s *Skeleton) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("skeleton", nil))
	rst := root.StyleRef()
	if s.lines > 1 {
		rst.FlexCol()
		rst.SetGap(def(8))
		if s.width > 0 {
			rst.W(px(s.width))
		} else {
			rst.W_Full()
		}
		for i := 0; i < s.lines; i++ {
			root.Child(s.pulse(w, s.block(w, s.width, i == s.lines-1), i))
		}
		s.tick(w)
		return root
	}
	// A widthless skeleton stretches: its block is W_Full, and a percentage
	// inside an auto-width root resolves to zero, so the root must take the
	// parent width itself.
	if s.width <= 0 && !s.circle {
		rst.W_Full()
	}
	root.Child(s.pulse(w, s.block(w, s.width, false), 0))
	s.tick(w)
	return root
}

// tick keeps the shared pulse animation redrawing while it is visible.
func (s *Skeleton) tick(w *gpui.Window) {
	born := w.NowMilliseconds()
	ovlStartTicker(w, func(nowMS int64) bool {
		if s.lastPaintMS == 0 {
			return nowMS-born < ovlTickStaleMS
		}
		return nowMS-s.lastPaintMS < ovlTickStaleMS
	})
}
