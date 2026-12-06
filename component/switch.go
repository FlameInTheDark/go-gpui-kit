package component

import (
	"time"

	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/motion"
)

// Switch renders a pill toggle with a sliding thumb (the kit switch).
// Clicking toggles the checked state; the thumb sits at the left (off) or
// right (on) edge of the track.
type Switch struct {
	checked    bool
	disabled   bool
	label      string
	onColor    gc.Hsla
	hasOnColor bool
	size       Size
	onChange   func(checked bool, w *gpui.Window)

	// thumb animates the travel between the start and end edges with the
	// move spring curve (0 = off, 1 = on).
	thumb *motion.Animated[float32]

	root *elements.Div
}

// NewSwitch creates an unchecked switch.
func NewSwitch() *Switch { return &Switch{size: SizeMd} }

// Checked sets the checked state.
func (s *Switch) Checked(v bool) *Switch { s.checked = v; return s }

// IsChecked reports the checked state.
func (s *Switch) IsChecked() bool { return s.checked }

// SetChecked sets the checked state.
func (s *Switch) SetChecked(v bool) { s.checked = v }

// Selected implements Selectable (checked state).
func (s *Switch) Selected() bool { return s.checked }

// SetSelected implements Selectable (checked state).
func (s *Switch) SetSelected(v bool) { s.checked = v }

// OnChange registers the handler fired with the next checked state after a
// click. Disabled switches do not fire it.
func (s *Switch) OnChange(f func(checked bool, w *gpui.Window)) *Switch {
	s.onChange = f
	return s
}

// Disabled implements Disableable.
func (s *Switch) Disabled() bool { return s.disabled }

// SetDisabled implements Disableable.
func (s *Switch) SetDisabled(v bool) { s.disabled = v }

// Label sets an optional label rendered next to the track.
func (s *Switch) Label(text string) *Switch { s.label = text; return s }

// OnColor sets the track color while checked (default PrimaryBackground).
func (s *Switch) OnColor(c gc.Hsla) *Switch { s.onColor = c; s.hasOnColor = true; return s }

// Size switches the size step (track 28x16 for Xs/Sm, 36x20 for Md,
// 44x24 for Lg/Xl).
func (s *Switch) Size(size Size) *Switch { s.size = size; return s }

// selSwitchTrack returns the track and thumb side lengths for the size.
func selSwitchTrack(size Size) (trackW, trackH, thumb float32) {
	switch size {
	case SizeXs, SizeSm:
		return 28, 16, 12
	case SizeLg, SizeXl:
		return 44, 24, 20
	default:
		return 36, 20, 16
	}
}

// ElementID implements gpui.Element.
func (s *Switch) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Switch) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Switch) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Switch) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *Switch) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	trackW, trackH, thumb := selSwitchTrack(s.size)
	inset := float32(2)

	d := elements.NewDiv()
	d.ID(idFor("switch", s.label))
	st := d.StyleRef()
	st.Flex()
	st.ItemsStart()
	st.SetGapX(def(8))
	if s.disabled {
		st.CursorNotAllowed()
	} else {
		st.CursorPointer()
	}

	track := elements.NewDiv()
	track.ID(idFor("switch-track", s.label))
	tst := track.StyleRef()
	tst.Relative()
	tst.SetSize(px(trackW), px(trackH))
	tst.FlexNone()
	if t.Radius >= 4 {
		tst.Rounded_Full()
	} else {
		tst.Rounded(abs(t.Radius))
	}
	onColor := s.onColor
	if !s.hasOnColor {
		onColor = t.PrimaryBackground
	}
	offColor := t.SwitchBackground
	if s.disabled {
		if s.checked {
			onColor = onColor.Opacity(0.5)
		} else {
			offColor = offColor.Opacity(0.5)
		}
	}
	if s.checked {
		tst.BgColor(onColor)
	} else {
		tst.BgColor(offColor)
	}

	thumbEl := elements.NewDiv()
	thumbEl.ID(idFor("switch-thumb", s.label))
	ust := thumbEl.StyleRef()
	ust.Absolute()
	ust.SetSize(px(thumb), px(thumb))
	ust.Rounded_Full()
	ust.BgColor(t.SwitchThumbBackground)
	ust.Top(px((trackH - thumb) / 2))
	target := float32(0)
	if s.checked {
		target = 1
	}
	move := motion.New(280 * time.Millisecond).WithEasing(elements.EaseOutCubic())
	if s.thumb == nil {
		s.thumb = motion.NewAnimated(target, move,
			func(from, to, progress float32) float32 { return from + (to-from)*progress },
			func(a, b float32) bool { return a == b })
		s.thumb.JumpTo(target)
	}
	s.thumb.Set(target, move, time.UnixMilli(w.NowMilliseconds()))
	sample := s.thumb.Sample(time.UnixMilli(w.NowMilliseconds()))
	if sample.IsActive {
		scheduleAnimationFrame(w)
	}
	travel := trackW - thumb - inset*2
	if travel < 0 {
		travel = 0
	}
	ust.Left(px(inset + sample.Value*travel))
	track.Child(thumbEl)

	if s.label != "" {
		color := t.Foreground
		if s.disabled {
			color = t.MutedForeground
		}
		lbl := labelText(s.label, color, s.size.fontSize())
		d.Children(track, lbl)
	} else {
		d.Child(track)
	}

	d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		if s.disabled {
			return
		}
		s.checked = !s.checked
		if s.onChange != nil {
			s.onChange(s.checked, w)
		}
		w.Refresh()
	})
	return d
}
