package component

import (
	"math"
	"sync"
	"time"

	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/render"
	"github.com/FlameInTheDark/go-gpui/style"
)

// ---------------------------------------------------------------------------
// ovlAnimator: shared per-window frame ticker.
//
// The elements.Animation API recomputes its progress on every frame but does
// not schedule frames itself, so a component that animates from wall-clock
// time (spinner, shimmer) stops animating as soon as the application goes
// idle. The ticker below keeps a dirty window while at least one registered
// animator was painted recently, and stops by itself shortly after its
// components leave the tree. Timers are only armed when the host can
// deliver them on the UI thread (CanScheduleTimers); single-threaded hosts
// drive frames through their own loop.
// ---------------------------------------------------------------------------

const (
	ovlTickInterval = 33 * time.Millisecond
	ovlTickStaleMS  = int64(2 * time.Second / time.Millisecond)
)

type ovlTicker struct {
	regs []func(nowMS int64) bool
}

var (
	ovlTickerMu    sync.Mutex
	ovlTickerState = map[*gpui.Window]*ovlTicker{}
)

// ovlStartTicker registers an animator liveness callback for the window and
// makes sure the tick loop is running. The callback returns true while its
// component should keep animating.
func ovlStartTicker(w *gpui.Window, alive func(nowMS int64) bool) {
	if !w.CanScheduleTimers() {
		return
	}
	ovlTickerMu.Lock()
	ts := ovlTickerState[w]
	if ts == nil {
		ts = &ovlTicker{}
		ovlTickerState[w] = ts
	}
	ts.regs = append(ts.regs, alive)
	start := len(ts.regs) == 1
	ovlTickerMu.Unlock()
	if start {
		w.ScheduleAfter(ovlTickInterval, ovlTickerTick)
	}
}

// ovlTickerTick prunes stale registrations, requests a frame while any
// animator is alive and re-arms itself.
func ovlTickerTick(w *gpui.Window) {
	ovlTickerMu.Lock()
	ts := ovlTickerState[w]
	if ts == nil {
		ovlTickerMu.Unlock()
		return
	}
	now := w.NowMilliseconds()
	kept := ts.regs[:0]
	active := false
	for _, f := range ts.regs {
		if f(now) {
			active = true
			kept = append(kept, f)
		}
	}
	ts.regs = kept
	if len(kept) == 0 {
		delete(ovlTickerState, w)
		ovlTickerMu.Unlock()
		return
	}
	ovlTickerMu.Unlock()
	if active {
		w.Refresh()
	}
	w.ScheduleAfter(ovlTickInterval, ovlTickerTick)
}

// Spinner is an animated loading indicator (the kit spinner): a three
// quarter arc rotating around its center.
type Spinner struct {
	size        float32
	color       gc.Hsla
	hasColor    bool
	speed       float32 // revolutions per second
	frameT      float32 // last Animation progress (0..1)
	lastPaintMS int64

	root *elements.Div
}

// NewSpinner creates a 16px spinner spinning once per 0.8 seconds, matching
// the medium default.
func NewSpinner() *Spinner { return &Spinner{size: 16, speed: 1.25} }

// Size sets the spinner side length (default 16).
func (s *Spinner) Size(v float32) *Spinner { s.size = v; return s }

// Color sets the arc color (default Foreground).
func (s *Spinner) Color(c gc.Hsla) *Spinner { s.color = c; s.hasColor = true; return s }

// Speed sets the rotation speed in revolutions per second (default 1.25).
func (s *Spinner) Speed(v float32) *Spinner { s.speed = v; return s }

// ElementID implements gpui.Element.
func (s *Spinner) ElementID() gpui.ElementId {
	if s.root == nil {
		return gpui.ElementId{}
	}
	return s.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (s *Spinner) RequestLayout(w *gpui.Window) { s.root = mountRoot(s.build(w), w) }

// Prepaint implements gpui.Element.
func (s *Spinner) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(s.root, w, bounds)
}

// Paint implements gpui.Element.
func (s *Spinner) Paint(w *gpui.Window) { s.root.Paint(w) }

func (s *Spinner) build(w *gpui.Window) *elements.Div {
	if s.size <= 0 {
		s.size = 16
	}
	if s.speed <= 0 {
		s.speed = 1.25
	}
	color := s.color
	if !s.hasColor {
		color = themed(w).Foreground
	}
	canvas := elements.NewCanvas(nil, s.paint(color))
	cst := canvas.StyleRef()
	cst.W(px(s.size))
	cst.H(px(s.size))
	// The Animation element recomputes frameT on every frame; the arc angle
	// is derived from it in the canvas paint callback.
	anim := elements.NewAnimation(int64(float32(time.Second/time.Millisecond) / s.speed)).WithRepeat()
	sp := elements.WithAnimation(idFor("spinner", nil), anim, canvas, func(child gpui.Element, t float32) gpui.Element {
		s.frameT = t
		return child
	})
	root := elements.NewDiv()
	root.ID(idFor("spinner", nil))
	root.Child(sp)
	born := w.NowMilliseconds()
	ovlStartTicker(w, func(nowMS int64) bool {
		if s.lastPaintMS == 0 {
			return nowMS-born < ovlTickStaleMS
		}
		return nowMS-s.lastPaintMS < ovlTickStaleMS
	})
	return root
}

// paint draws the rotating lucide-loader spokes at the canvas bounds.
func (s *Spinner) paint(color gc.Hsla) func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	return func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
		wpx := bounds.Size.Width.AsF32()
		hpx := bounds.Size.Height.AsF32()
		if wpx <= 0 || hpx <= 0 {
			return
		}
		d := minF(wpx, hpx)
		sw := d * 2 / 24
		if sw < 1.5 {
			sw = 1.5
		}
		inner := d * 4 / 24
		outer := d * 10 / 24
		cx := bounds.Origin.X.AsF32() + wpx/2
		cy := bounds.Origin.Y.AsF32() + hpx/2
		rot := float64(s.frameT) * 2 * math.Pi
		b := render.NewPathBuilder()
		for i := 0; i < 8; i++ {
			a := rot + float64(i)*math.Pi/4
			ca, sa := float32(math.Cos(a)), float32(math.Sin(a))
			b.MoveTo(geometry.Point[float32]{X: cx + inner*ca, Y: cy + inner*sa})
			b.LineTo(geometry.Point[float32]{X: cx + outer*ca, Y: cy + outer*sa})
		}
		w.PaintPath(b.Stroke(sw), bounds, color)
		s.lastPaintMS = w.NowMilliseconds()
	}
}

func clampF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ovlSolidQuadStyle builds a solid-background quad style for PaintQuad.
func ovlSolidQuadStyle(c gc.Hsla) style.Style {
	st := style.DefaultStyle()
	bg := gc.SolidBackground(c)
	st.Background = &bg
	return st
}
