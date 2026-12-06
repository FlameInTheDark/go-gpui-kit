package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// defaultResizeHandleWidth is the grip thickness between panels.
const defaultResizeHandleWidth float32 = 4

// ResizablePanel describes one panel of a ResizablePanelGroup.
type ResizablePanel struct {
	// ID identifies the panel in OnResize callbacks.
	ID string
	// Content is the panel body element, used when ContentFn is nil.
	Content gpui.Element
	// ContentFn builds the panel body during every layout pass, so the
	// content can read the current theme and component state. It takes
	// precedence over Content. Declarative views should prefer it: the
	// panel group itself is stateful (drag in progress and panel sizes),
	// so it is created once and its content is rebuilt per frame.
	ContentFn func(w *gpui.Window) gpui.Element
	// Size is the panel size in logical pixels along the group axis; 0 lets
	// the panel flex into the remaining space.
	Size float32
	// Min is the smallest allowed size (0 = no minimum).
	Min float32
	// Max is the largest allowed size (0 = unbounded).
	Max float32
}

// ResizablePanelGroup lays out panels in a row or column with draggable
// resize grips between neighbors (the kit resizable, condensed to a flat,
// standalone group).
type ResizablePanelGroup struct {
	panels      []ResizablePanel
	direction   string
	onResize    func(sizes []float32, w *gpui.Window)
	handleWidth float32

	// drag state
	dragging    bool
	dragIndex   int
	dragStartX  float32
	dragStartY  float32
	dragSizeA   float32
	dragSizeB   float32
	hoverGrip   int
	pressedGrip int
	panelEls    []*elements.Div
	areaHitbox  gpui.Hitbox
	root        *elements.Div
}

// NewResizablePanelGroup creates a horizontal panel group.
func NewResizablePanelGroup(panels ...ResizablePanel) *ResizablePanelGroup {
	return &ResizablePanelGroup{panels: panels, direction: "h", handleWidth: defaultResizeHandleWidth, hoverGrip: -1, pressedGrip: -1}
}

// Direction switches the layout axis ("h" or "v"; default "h").
func (g *ResizablePanelGroup) Direction(d string) *ResizablePanelGroup {
	if d == "h" || d == "v" {
		g.direction = d
	}
	return g
}

// OnResize registers the handler fired during drags with the current panel
// sizes.
func (g *ResizablePanelGroup) OnResize(f func(sizes []float32, w *gpui.Window)) *ResizablePanelGroup {
	g.onResize = f
	return g
}

// HandleWidth sets the grip thickness (default 4).
func (g *ResizablePanelGroup) HandleWidth(w float32) *ResizablePanelGroup {
	if w > 0 {
		g.handleWidth = w
	}
	return g
}

// Sizes returns the current panel sizes.
func (g *ResizablePanelGroup) Sizes() []float32 {
	out := make([]float32, len(g.panels))
	for i, p := range g.panels {
		out[i] = p.Size
	}
	return out
}

// SetSize updates a panel's size by ID (no callback fired).
func (g *ResizablePanelGroup) SetSize(id string, size float32) *ResizablePanelGroup {
	for i := range g.panels {
		if g.panels[i].ID == id {
			g.panels[i].Size = size
		}
	}
	return g
}

// ElementID implements gpui.Element.
func (g *ResizablePanelGroup) ElementID() gpui.ElementId {
	if g.root == nil {
		return gpui.ElementId{}
	}
	return g.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (g *ResizablePanelGroup) RequestLayout(w *gpui.Window) {
	g.root = mountRoot(g.build(w), w)
}

// Prepaint implements gpui.Element.
func (g *ResizablePanelGroup) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	g.areaHitbox = w.InsertHitbox(bounds, gpui.HitboxNormal)
	prepaintRoot(g.root, w, bounds)
}

// Paint implements gpui.Element.
func (g *ResizablePanelGroup) Paint(w *gpui.Window) {
	g.root.Paint(w)
	if g.dragging {
		g.registerDragListeners(w)
	}
}

func (g *ResizablePanelGroup) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("resizable-group", nil))
	st := root.StyleRef()
	st.Flex()
	st.MinW_0()
	st.W_Full()
	st.H_Full()
	if g.direction == "v" {
		st.FlexCol()
	}

	g.panelEls = make([]*elements.Div, len(g.panels))
	for i := range g.panels {
		if i > 0 {
			root.Child(g.buildGrip(w, i-1))
		}
		p := g.panels[i]
		body := elements.NewDiv()
		body.ID(idFor("resizable-panel", p.ID))
		bs := body.StyleRef()
		bs.FlexCol()
		bs.MinW_0()
		bs.OverflowHidden()
		if p.Size > 0 {
			if g.direction == "v" {
				bs.H(px(p.Size))
				bs.FlexNone()
			} else {
				bs.W(px(p.Size))
				bs.FlexNone()
			}
		} else {
			bs.Flex1()
		}
		if p.ContentFn != nil {
			if content := p.ContentFn(w); content != nil {
				body.Child(content)
			}
		} else if p.Content != nil {
			body.Child(p.Content)
		}
		g.panelEls[i] = body
		root.Child(body)
	}
	return root
}

// buildGrip renders the drag handle between panels[index] and panels[index+1].
func (g *ResizablePanelGroup) buildGrip(w *gpui.Window, index int) *elements.Div {
	t := themed(w)
	grip := elements.NewDiv()
	grip.ID(idFor("resize-grip", index))
	st := grip.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.FlexNone()
	if g.direction == "v" {
		st.W_Full()
		st.H(px(g.handleWidth))
		st.CursorRowResize()
	} else {
		st.W(px(g.handleWidth))
		st.H_Full()
		st.CursorColResize()
	}
	// Resting 1px hairline centered in the grip; a pill grows along the
	// hairline as the pointer engages it (the kit resizable indicator:
	// idle 0, hover 20px @0.35, pressed 28px @0.6, dragging 44px @0.9).
	line := elements.NewDiv()
	ls := line.StyleRef()
	ls.BgColor(t.Border)
	ls.FlexNone()
	if g.direction == "v" {
		ls.W_Full()
		ls.H(px(1))
		ls.ItemsStart()
		ls.JustifyCenter()
	} else {
		ls.W(px(1))
		ls.H_Full()
		ls.ItemsCenter()
	}
	length, opacity := float32(0), float32(0)
	if g.dragging && g.dragIndex == index {
		length, opacity = 44, 0.9
	} else if g.pressedGrip == index {
		length, opacity = 28, 0.6
	} else if g.hoverGrip == index {
		length, opacity = 20, 0.35
	}
	if length > 0.5 {
		pill := elements.NewDiv()
		ps := pill.StyleRef()
		ps.FlexNone()
		ps.Rounded(abs(1.5))
		ps.BgColor(t.MutedForeground.Opacity(opacity))
		if g.direction == "v" {
			// Horizontal divider: the pill runs across the hairline.
			ps.H(px(3))
			ps.W(px(length))
			ps.Mt(px(-1))
		} else {
			ps.W(px(3))
			ps.H(px(length))
			ps.Ml(px(-1))
		}
		line.Child(pill)
	}
	grip.OnHover(func(hovered bool, w *gpui.Window) {
		next := -1
		if hovered {
			next = index
		}
		if g.hoverGrip != next {
			g.hoverGrip = next
			w.Refresh()
		}
	})
	grip.Child(line)

	startDrag := func(ev platform.MouseDownEvent, w *gpui.Window) {
		if index+1 >= len(g.panels) {
			return
		}
		a := panelAxisSize(g.panelEls[index], w, g.direction)
		b := panelAxisSize(g.panelEls[index+1], w, g.direction)
		if a <= 0 || b <= 0 {
			return
		}
		g.dragging = true
		g.pressedGrip = index
		g.dragIndex = index
		g.dragStartX = ev.Position.X.AsF32()
		g.dragStartY = ev.Position.Y.AsF32()
		g.dragSizeA = a
		g.dragSizeB = b
		w.Refresh()
	}
	grip.OnMouseDown(startDrag)
	return grip
}

// panelAxisSize reads the laid-out size of a panel along the group axis.
func panelAxisSize(el *elements.Div, w *gpui.Window, direction string) float32 {
	if el == nil {
		return 0
	}
	b := w.ElementBounds(el)
	if direction == "v" {
		return b.Size.Height.AsF32()
	}
	return b.Size.Width.AsF32()
}

// registerDragListeners wires the window-level move and release listeners for
// the active drag; they are registered during paint so the drag keeps working
// while the pointer travels over the panels, not only over the thin grip. The
// release listener is window-wide, so letting go outside the group still ends
// the drag.
func (g *ResizablePanelGroup) registerDragListeners(w *gpui.Window) {
	if g.areaHitbox.ID == 0 {
		return
	}
	vertical := g.direction == "v"
	w.OnMouseEvent("move", platform.ButtonLeft, g.areaHitbox, false, func(ev any, phase gpui.DispatchPhase, w *gpui.Window) {
		if phase != gpui.BubblePhase || !g.dragging {
			return
		}
		e := ev.(platform.MouseMoveEvent)
		if !e.Dragging() {
			// The release happened where the up listener could not see it
			// (the window lost the pointer): end the drag instead of
			// resizing on a later button-less move.
			g.dragging = false
			g.pressedGrip = -1
			w.Refresh()
			return
		}
		delta := e.Position.X.AsF32() - g.dragStartX
		if vertical {
			delta = e.Position.Y.AsF32() - g.dragStartY
		}
		g.applyDrag(delta, w)
	})
	// "global-up" matches a release anywhere in the window, so letting go
	// outside the group (or outside the window's client area edges) ends the
	// drag instead of leaving it stuck to the next pointer move.
	w.OnMouseEvent("global-up", platform.ButtonLeft, g.areaHitbox, false, func(ev any, phase gpui.DispatchPhase, w *gpui.Window) {
		if phase != gpui.BubblePhase {
			return
		}
		if g.dragging {
			g.dragging = false
			g.pressedGrip = -1
			w.Refresh()
		}
	})
}

// applyDrag adjusts the two panels around the dragged grip by delta,
// clamping to each panel's Min/Max, and fires OnResize.
func (g *ResizablePanelGroup) applyDrag(delta float32, w *gpui.Window) {
	i := g.dragIndex
	if i < 0 || i+1 >= len(g.panels) {
		return
	}
	total := g.dragSizeA + g.dragSizeB
	minA := g.panels[i].Min
	minB := g.panels[i+1].Min
	maxA := g.panels[i].Max
	if maxA <= 0 {
		maxA = total - minB
	}
	lower := minA
	if lower < 0 {
		lower = 0
	}
	upper := maxA
	if upper > total-minB {
		upper = total - minB
	}
	if upper < lower {
		upper = lower
	}
	a := clampF32(g.dragSizeA+delta, lower, upper)
	b := total - a

	g.panels[i].Size = a
	g.panels[i+1].Size = b
	if g.onResize != nil {
		sizes := make([]float32, len(g.panels))
		for j, p := range g.panels {
			sizes[j] = p.Size
		}
		g.onResize(sizes, w)
	}
	w.Refresh()
}
