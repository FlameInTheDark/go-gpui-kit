package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// TitleBarHeight is the default title bar height in logical pixels
// (upstream TITLE_BAR_HEIGHT).
const TitleBarHeight float32 = 34

// TitleBarOptions returns the titlebar options compatible with this
// component (upstream TitleBar::title_bar_options): a transparent
// titlebar the app draws itself. Use it as the base of the window
// options for any window that renders a TitleBar:
//
//	opts := component.TitleBarWindowOptions()
//	opts.Title = "My App"
//	demo.RunWithOptions(..., func(o *platform.WindowOptions) { *o = opts }, render)
func TitleBarOptions() platform.TitlebarOptions {
	return platform.TitlebarOptions{AppearsTransparent: true}
}

// TitleBarWindowOptions returns window options compatible with
// TitleBar (upstream TitleBar::window_options): a transparent
// titlebar plus client-side decorations, so the bar owns dragging
// and double-click itself instead of the OS frame.
func TitleBarWindowOptions() platform.WindowOptions {
	titlebar := TitleBarOptions()
	decorations := platform.DecorationsClient
	return platform.WindowOptions{
		Titlebar:          &titlebar,
		WindowDecorations: &decorations,
	}
}

// TitleBar renders a custom window title bar (the kit title bar): a
// themed strip (height 34 by default) with window dragging, caption
// controls, and arbitrary content. It mirrors upstream's TitleBar:
//
//   - Content is children laid out with space between (first child at
//     the start edge, last at the end edge) via Child/Children. The
//     legacy Left/title/Right slots still work and render a centered
//     title between them when no children are set.
//   - Pressing the bar arms a window move (unless an interactive
//     child such as a button or select took the press); the first
//     mouse move with the left button held starts the native drag.
//     Double-click toggles maximize, right-click shows the window
//     menu (client-decorated windows).
//   - Caption controls (minimize, maximize/restore, close) render at
//     the end edge, filtered by what the window manager supports and
//     hidden entirely under server-side decorations (where the WM
//     draws its own set). A custom OnClose handler replaces the
//     default close; upstream restricts that hook to Linux, the Go
//     kit honors it on every platform.
//   - StyleRef exposes the bar's style refinement (height, padding,
//     background, ...), applied after the defaults like upstream's
//     Styled implementation.
//
// Create the TitleBar once, outside the render function, and reuse
// it across frames: the drag state lives on the component (upstream
// keeps it in window state, which this framework does not expose).
// Pair it with client-side window decorations
// (TitleBarWindowOptions) — with server decorations the OS draws its
// own frame above this bar.
type TitleBar struct {
	title        string
	left         gpui.Element
	right        gpui.Element
	children     []gpui.Element
	onClose      func(w *gpui.Window)
	onMinimize   func(w *gpui.Window)
	onMaximize   func(w *gpui.Window)
	draggable    bool
	height       float32
	borderBottom bool
	customStyle  *style.StyleRefinement
	shouldMove   bool
	pressed      bool
	root         *elements.Div
}

// NewTitleBar creates a TitleBar with the given centered title
// (height 34, draggable). The title is the legacy slot form; use
// Child/Children for upstream-style arbitrary content.
func NewTitleBar(title string) *TitleBar {
	return &TitleBar{
		title:       title,
		height:      TitleBarHeight,
		draggable:   true,
		customStyle: style.NewStyleRefinement(),
	}
}

// Left sets an element rendered before the title (legacy slot form;
// ignored when Children are set).
func (t *TitleBar) Left(e gpui.Element) *TitleBar { t.left = e; return t }

// Right sets an element rendered after the title (legacy slot form;
// ignored when Children are set).
func (t *TitleBar) Right(e gpui.Element) *TitleBar { t.right = e; return t }

// Child appends one content element (upstream ParentElement.extend).
// Children are laid out with space between: the first at the start
// edge, the last at the end edge, before the caption controls.
func (t *TitleBar) Child(e gpui.Element) *TitleBar {
	t.children = append(t.children, e)
	return t
}

// Children appends content elements (see Child). When any children
// are set they replace the Left/title/Right slot layout.
func (t *TitleBar) Children(es ...gpui.Element) *TitleBar {
	t.children = append(t.children, es...)
	return t
}

// OnClose registers the close-button handler. When unset the close
// button closes the platform window directly. (Upstream restricts
// this hook to Linux because other platforms close through the OS;
// the Go kit honors it everywhere.)
func (t *TitleBar) OnClose(f func(w *gpui.Window)) *TitleBar { t.onClose = f; return t }

// OnMinimize registers the minimize-button handler. When unset the button
// minimizes the platform window directly.
func (t *TitleBar) OnMinimize(f func(w *gpui.Window)) *TitleBar { t.onMinimize = f; return t }

// OnMaximize registers the maximize-button handler. When unset the button
// toggles the platform window maximized state directly.
func (t *TitleBar) OnMaximize(f func(w *gpui.Window)) *TitleBar { t.onMaximize = f; return t }

// Draggable makes the bar start a native window-move gesture on press
// (double-click toggles maximize). Dragging is on by default
// (upstream always drags); this setter is kept for explicitness and
// compatibility.
func (t *TitleBar) Draggable() *TitleBar { t.draggable = true; return t }

// Height sets the bar height in logical pixels (default TitleBarHeight).
func (t *TitleBar) Height(v float32) *TitleBar {
	if v > 0 {
		t.height = v
	}
	return t
}

// BorderBottom draws the themed 1px bottom border (on by default; it is
// always painted). Kept as a no-op-compatible opt-in for existing callers.
func (t *TitleBar) BorderBottom() *TitleBar { t.borderBottom = true; return t }

// StyleRef returns the bar's style refinement, applied after the
// defaults (upstream's Styled implementation): height, padding,
// background, corner radii and the like can be overridden here.
func (t *TitleBar) StyleRef() *style.StyleRefinement {
	if t.customStyle == nil {
		t.customStyle = style.NewStyleRefinement()
	}
	return t.customStyle
}

// ElementID implements gpui.Element.
func (t *TitleBar) ElementID() gpui.ElementId {
	if t.root == nil {
		return gpui.ElementId{}
	}
	return t.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (t *TitleBar) RequestLayout(w *gpui.Window) { t.root = mountRoot(t.build(w), w) }

// Prepaint implements gpui.Element.
func (t *TitleBar) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(t.root, w, bounds)
}

// Paint implements gpui.Element.
func (t *TitleBar) Paint(w *gpui.Window) { t.root.Paint(w) }

// titleBarClientDecorated reports whether the window draws its own
// decorations (client), via the optional platform query. Backends
// without the query are assumed client-decorated (legacy behavior).
func titleBarClientDecorated(pw platform.PlatformWindow) bool {
	if q, ok := pw.(platform.DecorationsQuerier); ok {
		return q.Decorations() == platform.DecorationsClient
	}
	return true
}

// titleBarSupportedControls resolves minimize/maximize support via
// the optional platform query (default: both supported).
func titleBarSupportedControls(pw platform.PlatformWindow) (minimize, maximize bool) {
	minimize, maximize = true, true
	if q, ok := pw.(platform.WindowControlsQuerier); ok {
		wc := q.WindowControls()
		minimize, maximize = wc.Minimize, wc.Maximize
	}
	return minimize, maximize
}

func (t *TitleBar) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	pw := w.PlatformWindow()

	radius := float32(0)
	if !pw.IsMaximized() {
		radius = th.RadiusLg
	}

	bar := elements.NewDiv()
	bar.ID(idFor("title-bar", nil))
	st := bar.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.H(px(t.height))
	st.Pl(def(12))
	st.SetGap(def(8))
	st.RoundedTL(abs(radius))
	st.RoundedTR(abs(radius))
	// The implementation blends 55% title bar with 45% page background at the top,
	// fading to the plain title bar color at the bottom edge.
	mixed := gc.Hsla{}
	{
		trgb := th.TitleBarBackground.ToRgb()
		brgb := th.Background.ToRgb()
		mixed = gc.Rgba{
			R: trgb.R*0.55 + brgb.R*0.45,
			G: trgb.G*0.55 + brgb.G*0.45,
			B: trgb.B*0.55 + brgb.B*0.45,
			A: trgb.A*0.55 + brgb.A*0.45,
		}.Hsla()
	}
	st.Bg(gc.LinearGradient(180,
		gc.NewLinearColorStop(mixed, 0),
		gc.NewLinearColorStop(th.TitleBarBackground, 1)))
	st.TextColor(th.Foreground)
	st.SetBorderColor(th.TitleBarBorder)
	st.BorderB(abs(1))
	if t.customStyle != nil && !t.customStyle.IsEmpty() {
		*st = *st.Merge(t.customStyle)
	}

	if t.draggable {
		bar.KeyContext("titlebar")
		bar.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
			if ev.Button == platform.ButtonRight {
				t.shouldMove = false
				t.pressed = false
				if titleBarClientDecorated(w.PlatformWindow()) {
					w.PlatformWindow().ShowWindowMenu(ev.Position)
				}
				return
			}
			if ev.Button != platform.ButtonLeft {
				return
			}
			if ev.ClickCount >= 2 {
				// Second press of a double-click: OnClick toggles
				// maximize; do not arm a drag.
				t.shouldMove = false
				t.pressed = false
				return
			}
			// A control that took the press (button, select, ...)
			// prevents the default; its click must not turn into a
			// window move on the smallest motion.
			t.shouldMove = !w.DefaultPrevented()
			t.pressed = t.shouldMove
			if t.shouldMove {
				// Capture the pointer so move events keep arriving
				// on the bar even after the cursor leaves its 34px
				// strip (without capture the first move outside the
				// bar is delivered to whatever is under the cursor
				// and the drag never starts).
				if hb, ok := w.ListenerHitbox(); ok {
					w.CapturePointer(hb.ID)
				}
			}
		})
		bar.OnMouseMove(func(ev platform.MouseMoveEvent, w *gpui.Window) {
			if !t.pressed && !ev.Dragging() {
				t.shouldMove = false
				return
			}
			if t.shouldMove && t.pressed {
				t.shouldMove = false
				t.pressed = false
				w.ReleasePointer()
				w.PlatformWindow().StartWindowDrag()
				w.Refresh()
			}
		})
		bar.OnMouseUp(func(ev platform.MouseUpEvent, w *gpui.Window) {
			if ev.Button == platform.ButtonLeft {
				t.shouldMove = false
				t.pressed = false
			}
		})
		bar.OnMouseDownOut(func(_ platform.MouseDownEvent, _ *gpui.Window) {
			t.shouldMove = false
			t.pressed = false
		})
		bar.OnClick(func(ev gpui.ClickEvent, w *gpui.Window) {
			if ev.Up.ClickCount >= 2 {
				w.PlatformWindow().ToggleMaximize()
				w.Refresh()
			}
		})
	}

	inner := elements.NewDiv()
	inner.StyleRef().Flex().ItemsCenter().H_Full()
	inner.StyleRef().Flex1()
	inner.StyleRef().SetFlexShrink0()
	if pw.IsFullscreen() {
		inner.StyleRef().Pl(def(12))
	}
	if len(t.children) > 0 {
		inner.ID(idFor("title-bar-content", nil))
		inner.StyleRef().JustifyBetween()
		for _, c := range t.children {
			inner.Child(c)
		}
	} else {
		if t.left != nil {
			lead := elements.NewDiv()
			lead.ID(idFor("title-bar-left", nil))
			lead.StyleRef().Flex().ItemsCenter().SetGap(def(8))
			lead.Child(t.left)
			inner.Child(lead)
		}

		center := elements.NewDiv()
		center.ID(idFor("title-bar-center", nil))
		cst := center.StyleRef()
		cst.Flex1()
		cst.Flex()
		cst.ItemsCenter()
		cst.JustifyCenter()
		cst.TextColor(th.Foreground)
		center.Child(navKitText(t.title, th.Foreground, th.FontSizeBase, 600))
		inner.Child(center)

		if t.right != nil {
			trail := elements.NewDiv()
			trail.ID(idFor("title-bar-right", nil))
			trail.StyleRef().Flex().ItemsCenter().SetGap(def(8))
			trail.Child(t.right)
			inner.Child(trail)
		}
	}
	bar.Child(inner)

	controls := elements.NewDiv()
	controls.ID(idFor("title-bar-controls", nil))
	cnst := controls.StyleRef()
	cnst.Flex()
	cnst.ItemsCenter()
	cnst.H_Full()
	cnst.SetFlexShrink0()
	// Under server-side decorations the WM draws its own caption
	// controls; drawing ours as well duplicates them (upstream gates
	// the same way on Linux).
	if titleBarClientDecorated(pw) {
		supMin, supMax := titleBarSupportedControls(pw)
		if supMin {
			controls.Child(titleBarButton(tbMinimize, th, 0, func(w *gpui.Window) {
				if t.onMinimize != nil {
					t.onMinimize(w)
				} else {
					w.PlatformWindow().Minimize()
				}
			}))
		}
		if supMax {
			kind := tbMaximize
			if pw.IsMaximized() {
				kind = tbRestore
			}
			controls.Child(titleBarButton(kind, th, 0, func(w *gpui.Window) {
				if t.onMaximize != nil {
					t.onMaximize(w)
				} else {
					w.PlatformWindow().ToggleMaximize()
				}
			}))
		}
		controls.Child(titleBarButton(tbClose, th, radius, func(w *gpui.Window) {
			if t.onClose != nil {
				t.onClose(w)
			} else {
				w.PlatformWindow().Close()
			}
		}))
	}
	bar.Child(controls)
	return bar
}

type titleBarControl int

const (
	tbMinimize titleBarControl = iota
	tbMaximize
	tbRestore
	tbClose
)

func (k titleBarControl) id() string {
	switch k {
	case tbMinimize:
		return "minimize"
	case tbMaximize:
		return "maximize"
	case tbRestore:
		return "restore"
	default:
		return "close"
	}
}

func (k titleBarControl) icon() icons.IconName {
	switch k {
	case tbMinimize:
		return icons.IconWindowMinimize
	case tbRestore:
		return icons.IconWindowRestore
	case tbMaximize:
		return icons.IconWindowMaximize
	default:
		return icons.IconWindowClose
	}
}

// titleBarButton renders one caption control cell, TITLE_BAR_HEIGHT
// wide and full-height (upstream WindowControl). The close button
// hovers/active to the danger colors; the others to the secondary
// hover/active colors, with matching foregrounds. Pressing a control
// prevents the default action and stops propagation so the press
// never arms a title-bar drag (upstream Linux behavior; harmless
// elsewhere). Note: the glyph color itself is set explicitly (the
// framework's Svg takes its color at construction), so hover changes
// the background and any text color, while the icon keeps the
// foreground color.
func titleBarButton(kind titleBarControl, th *theme.Theme, cornerRadius float32, onClick func(w *gpui.Window)) *elements.Div {
	hoverBg, activeBg, hoverFg := th.SecondaryHover, th.SecondaryActive, th.SecondaryForeground
	if kind == tbClose {
		hoverBg, activeBg, hoverFg = th.DangerBackground, th.DangerActive, th.DangerForeground
	}
	d := elements.NewDiv()
	d.ID(idFor("title-bar-btn", kind.id()))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.W(px(TitleBarHeight))
	st.H_Full()
	st.SetFlexShrink0()
	if kind == tbClose && cornerRadius > 0 {
		st.RoundedTR(abs(cornerRadius))
	}
	st.CursorPointer()
	d.Hover(func(hs *style.StyleRefinement) {
		hs.BgColor(hoverBg)
		hs.TextColor(hoverFg)
	})
	d.Active(func(as *style.StyleRefinement) {
		as.BgColor(activeBg)
		as.TextColor(hoverFg)
	})
	d.OnMouseDown(func(_ platform.MouseDownEvent, w *gpui.Window) {
		w.PreventDefault()
		w.StopPropagation()
	})
	d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		w.StopPropagation()
		if onClick != nil {
			onClick(w)
		}
		w.Refresh()
	})
	d.Child(icons.Svg(kind.icon(), 14, th.Foreground))
	return d
}
