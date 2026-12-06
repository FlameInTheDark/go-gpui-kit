package component

import (
	"fmt"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// dockTabBarHeight is the height of the panel tab strip.
const dockTabBarHeight float32 = 36

// pct returns a percentage length.
func pct(v float32) geometry.Length {
	return geometry.LengthFromDefinite(geometry.RelativeDefinite(v))
}

// ElementID implements gpui.Element.
func (d *DockArea) ElementID() gpui.ElementId {
	if d.root == nil {
		return gpui.ElementId{}
	}
	return d.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (d *DockArea) RequestLayout(w *gpui.Window) {
	d.syncActive(w)
	d.root = mountRoot(d.build(w), w)
}

// Prepaint implements gpui.Element.
func (d *DockArea) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	d.areaBounds = bounds
	prepaintRoot(d.root, w, bounds)
}

// Paint implements gpui.Element.
func (d *DockArea) Paint(w *gpui.Window) {
	d.root.Paint(w)
	if w.ActiveDrag() == nil {
		d.emptyHoverNode = 0
	}
	if d.dragging || d.dockDragging {
		d.registerDragListeners(w)
	}
}

// build renders the area.
func (d *DockArea) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	d.lastTabs = map[NodeID]*elements.Div{}
	root := elements.NewDiv()
	root.ID(idFor("dock-area", nil))
	st := root.StyleRef()
	st.Flex()
	st.Relative()
	st.MinW_0()
	st.MinH_0()
	st.OverflowHidden()
	st.BgColor(t.Background)
	root.TrackFocus(d.focus)
	root.TabIndex(0)
	root.OnMouseDown(func(platform.MouseDownEvent, *gpui.Window) {
		w.Focus(d.focus)
	})
	root.OnKeyDown(func(ev platform.KeyDownEvent, w *gpui.Window) {
		d.handleShortcut(ev, w)
	})
	if d.width > 0 || d.height > 0 {
		st.FlexNone()
	}
	if d.width > 0 {
		st.W(px(d.width))
	} else {
		st.W_Full()
	}
	if d.height > 0 {
		st.H(px(d.height))
	} else {
		st.H_Full()
	}

	// A zoomed group replaces the whole row.
	if d.zoomNode != 0 {
		if tree := d.treeWithNode(d.zoomNode); tree != nil {
			if node := tree.FindNode(d.zoomNode); node != nil && node.Kind == PaneTabs {
				root.Child(d.renderTabs(w, node, d.zoomPlacement, true, false))
				return root
			}
		}
		d.zoomNode = 0
		d.zoomPlacement = ""
	}

	left := d.docks[DockLeft]
	if left != nil && left.open && left.tree != nil && !left.tree.Empty() {
		root.Child(d.renderDock(w, left))
		root.Child(d.renderDockGrip(w, DockLeft))
	}

	center := elements.NewDiv()
	cs := center.StyleRef()
	cs.FlexCol()
	cs.Flex1()
	cs.MinW_0()
	cs.MinH_0()
	center.Child(d.renderTree(w, d.center, DockCenter, false))

	bottom := d.docks[DockBottom]
	if bottom != nil && bottom.tree != nil && !bottom.tree.Empty() {
		if bottom.open {
			center.Child(d.renderDockGrip(w, DockBottom))
		}
		center.Child(d.renderDock(w, bottom))
	}
	root.Child(center)

	right := d.docks[DockRight]
	if right != nil && right.open && right.tree != nil && !right.tree.Empty() {
		root.Child(d.renderDockGrip(w, DockRight))
		root.Child(d.renderDock(w, right))
	}
	return root
}

// renderDock renders one side dock wrapper.
func (d *DockArea) renderDock(w *gpui.Window, r *dockRegion) *elements.Div {
	t := themed(w)
	wrap := elements.NewDiv()
	wrap.ID(idFor("dock-region", r.placement))
	st := wrap.StyleRef()
	st.FlexCol()
	st.FlexNone()
	st.MinW_0()
	st.MinH_0()
	st.OverflowHidden()
	st.BgColor(t.PanelBackground)
	if r.placement == DockBottom {
		st.W_Full()
		h := r.size
		if !r.open {
			h = ClosedBottomStrip
		}
		if h < ClosedBottomStrip {
			h = ClosedBottomStrip
		}
		st.H(px(h))
		if !r.open {
			st.SetBorderColor(t.Border)
			st.BorderT(abs(1))
		}
	} else {
		st.H_Full()
		st.W(px(r.size))
	}
	wrap.Child(d.renderTree(w, r.tree, r.placement, !r.open))
	return wrap
}

// renderTree renders a pane tree.
func (d *DockArea) renderTree(w *gpui.Window, tree *PaneTree, placement string, collapsed bool) *elements.Div {
	if tree == nil {
		return elements.NewDiv()
	}
	return d.renderNode(w, tree, tree.Root, placement, collapsed)
}

// renderNode dispatches on the node kind.
func (d *DockArea) renderNode(w *gpui.Window, tree *PaneTree, node *PaneNode, placement string, collapsed bool) *elements.Div {
	if node == nil {
		return elements.NewDiv()
	}
	if node.Kind == PaneTabs {
		return d.renderTabs(w, node, placement, false, collapsed)
	}
	return d.renderSplit(w, tree, node, placement, collapsed)
}

// renderSplit renders a split with grips between neighbors.
func (d *DockArea) renderSplit(w *gpui.Window, tree *PaneTree, node *PaneNode, placement string, collapsed bool) *elements.Div {
	t := themed(w)
	container := elements.NewDiv()
	container.ID(idFor("dock-split", int(node.ID)))
	st := container.StyleRef()
	st.Flex()
	st.MinW_0()
	st.MinH_0()
	st.Flex1()
	vertical := node.Axis == Vertical
	if vertical {
		st.FlexCol()
	}
	wrappers := make([]*elements.Div, len(node.Children))
	for i, child := range node.Children {
		if i > 0 {
			container.Child(d.renderPaneGrip(w, tree, node, i-1))
		}
		wrap := elements.NewDiv()
		ws := wrap.StyleRef()
		ws.FlexCol()
		ws.MinW_0()
		ws.MinH_0()
		ws.OverflowHidden()
		size := float32(0)
		if i < len(node.Sizes) {
			size = node.Sizes[i]
		}
		if size > 0 {
			ws.FlexNone()
			if vertical {
				ws.H(px(size))
			} else {
				ws.W(px(size))
			}
		} else {
			ws.Flex1()
		}
		wrap.Child(d.renderNode(w, tree, child, placement, collapsed))
		wrappers[i] = wrap
		container.Child(wrap)
	}
	d.splitEls[node.ID] = wrappers
	container.OnChildrenPrepainted(func(_ []geometry.Bounds[geometry.Pixels], w *gpui.Window) {
		sizes := make([]float32, len(wrappers))
		for i, el := range wrappers {
			b := w.ElementBounds(el)
			if vertical {
				sizes[i] = b.Size.Height.AsF32()
			} else {
				sizes[i] = b.Size.Width.AsF32()
			}
		}
		d.measured[node.ID] = sizes
	})
	_ = t
	return container
}

// renderPaneGrip renders a splitter inside a pane tree.
func (d *DockArea) renderPaneGrip(w *gpui.Window, tree *PaneTree, parent *PaneNode, index int) *elements.Div {
	t := themed(w)
	vertical := parent.Axis == Vertical
	grip := elements.NewDiv()
	grip.ID(idFor("dock-pane-grip", int(parent.ID)*1000+index))
	gs := grip.StyleRef()
	gs.Flex()
	gs.ItemsCenter()
	gs.JustifyCenter()
	gs.FlexNone()
	if vertical {
		gs.W_Full()
		gs.H(px(SplitterThickness))
		gs.CursorRowResize()
	} else {
		gs.W(px(SplitterThickness))
		gs.H_Full()
		gs.CursorColResize()
	}
	line := elements.NewDiv()
	ls := line.StyleRef()
	ls.BgColor(t.Border)
	ls.FlexNone()
	if vertical {
		ls.W_Full()
		ls.H(px(1))
	} else {
		ls.W(px(1))
		ls.H_Full()
	}
	grip.Child(line)
	grip.OnHover(func(hovered bool, _ *gpui.Window) {
		if hovered {
			line.StyleRef().BgColor(t.DragBorder)
		} else {
			line.StyleRef().BgColor(t.Border)
		}
	})
	grip.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
		d.beginPaneDrag(w, tree, parent, index, ev)
	})
	return grip
}

// beginPaneDrag captures the two neighbor sizes at drag start.
func (d *DockArea) beginPaneDrag(w *gpui.Window, tree *PaneTree, parent *PaneNode, index int, ev platform.MouseDownEvent) {
	els := d.splitEls[parent.ID]
	if index < 0 || index+1 >= len(els) {
		return
	}
	vertical := parent.Axis == Vertical
	a := paneAxisSize(els[index], w, vertical)
	b := paneAxisSize(els[index+1], w, vertical)
	if a <= 0 || b <= 0 {
		return
	}
	d.dragging = true
	d.dragTree = tree
	d.dragNode = parent
	d.dragIndex = index
	d.dragStartX = ev.Position.X.AsF32()
	d.dragStartY = ev.Position.Y.AsF32()
	d.dragSizeA = a
	d.dragSizeB = b
	w.Refresh()
}

// paneAxisSize reads a laid-out size along the split axis.
func paneAxisSize(el *elements.Div, w *gpui.Window, vertical bool) float32 {
	if el == nil {
		return 0
	}
	b := w.ElementBounds(el)
	if vertical {
		return b.Size.Height.AsF32()
	}
	return b.Size.Width.AsF32()
}

// renderDockGrip renders the resize handle between a dock and the center.
func (d *DockArea) renderDockGrip(w *gpui.Window, placement string) *elements.Div {
	t := themed(w)
	grip := elements.NewDiv()
	grip.ID(idFor("dock-resize", placement))
	gs := grip.StyleRef()
	gs.Flex()
	gs.ItemsCenter()
	gs.JustifyCenter()
	gs.FlexNone()
	if placement == DockBottom {
		gs.W_Full()
		gs.H(px(SplitterThickness))
		gs.CursorRowResize()
	} else {
		gs.W(px(SplitterThickness))
		gs.H_Full()
		gs.CursorColResize()
	}
	line := elements.NewDiv()
	ls := line.StyleRef()
	ls.BgColor(t.Border)
	ls.FlexNone()
	if placement == DockBottom {
		ls.W_Full()
		ls.H(px(1))
	} else {
		ls.W(px(1))
		ls.H_Full()
	}
	grip.Child(line)
	grip.OnHover(func(hovered bool, _ *gpui.Window) {
		if hovered {
			line.StyleRef().BgColor(t.DragBorder)
		} else {
			line.StyleRef().BgColor(t.Border)
		}
	})
	grip.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
		d.beginDockDrag(w, placement, ev)
	})
	return grip
}

// beginDockDrag starts a dock extent drag.
func (d *DockArea) beginDockDrag(w *gpui.Window, placement string, ev platform.MouseDownEvent) {
	r := d.docks[placement]
	if r == nil {
		return
	}
	d.dockDragging = true
	d.dockPlacement = placement
	d.dockStartX = ev.Position.X.AsF32()
	d.dockStartY = ev.Position.Y.AsF32()
	d.dockStartSize = r.size
	w.Refresh()
}

// registerDragListeners wires window-level move and release listeners for the
// active drag.
func (d *DockArea) registerDragListeners(w *gpui.Window) {
	if d.areaBounds.Size.Width.AsF32() <= 0 {
		return
	}
	hb := w.InsertHitbox(d.areaBounds, gpui.HitboxNormal)
	_ = hb
	w.OnMouseEvent("move", platform.ButtonLeft, hb, false, func(ev any, phase gpui.DispatchPhase, w *gpui.Window) {
		if phase != gpui.BubblePhase {
			return
		}
		e := ev.(platform.MouseMoveEvent)
		if !e.Dragging() {
			d.endDrag(w)
			return
		}
		if d.dragging {
			d.applyPaneDrag(e.Position.X.AsF32()-d.dragStartX, e.Position.Y.AsF32()-d.dragStartY, w)
		} else if d.dockDragging {
			d.applyDockDrag(e.Position.X.AsF32()-d.dockStartX, e.Position.Y.AsF32()-d.dockStartY, w)
		}
	})
	w.OnMouseEvent("global-up", platform.ButtonLeft, hb, false, func(ev any, phase gpui.DispatchPhase, w *gpui.Window) {
		if phase != gpui.BubblePhase {
			return
		}
		d.endDrag(w)
	})
}

// stopDrag clears drag state.
func (d *DockArea) endDrag(w *gpui.Window) {
	if !d.dragging && !d.dockDragging {
		return
	}
	if d.dockDragging {
		if r := d.docks[d.dockPlacement]; r != nil && d.dockPlacement == DockBottom {
			if !r.open || r.size < PanelMinSize {
				if r.size >= (ClosedBottomStrip+PanelMinSize)/2 {
					r.open = true
					r.size = PanelMinSize
				} else {
					r.open = false
					r.size = ClosedBottomStrip
				}
			}
		}
	}
	d.dragging = false
	d.dockDragging = false
	d.dragNode = nil
	d.hoverActive = false
	d.emptyHoverNode = 0
	d.changed(w)
}

// applyPaneDrag adjusts two adjacent split children.
func (d *DockArea) applyPaneDrag(dx, dy float32, w *gpui.Window) {
	parent := d.dragNode
	if parent == nil {
		return
	}
	total := d.dragSizeA + d.dragSizeB
	lower := float32(PanelMinSize)
	upper := total - PanelMinSize
	if upper < lower {
		lower = total / 2
		upper = lower
	}
	delta := dx
	if parent.Axis == Vertical {
		delta = dy
	}
	a := clampF32(d.dragSizeA+delta, lower, upper)
	b := total - a
	parent.Sizes[d.dragIndex] = a
	parent.Sizes[d.dragIndex+1] = b
	d.changed(w)
}

// applyDockDrag resizes a dock.
func (d *DockArea) applyDockDrag(dx, dy float32, w *gpui.Window) {
	r := d.docks[d.dockPlacement]
	if r == nil {
		return
	}
	var size float32
	switch d.dockPlacement {
	case DockLeft:
		size = d.dockStartSize + dx
	case DockRight:
		size = d.dockStartSize - dx
	case DockBottom:
		size = d.dockStartSize - dy
	}
	d.dockMoved = true
	if d.dockPlacement == DockBottom {
		if size < ClosedBottomStrip {
			size = ClosedBottomStrip
		}
		max := d.areaBounds.Size.Height.AsF32() - PanelMinSize
		if max > 0 && size > max {
			size = max
		}
		r.size = size
		r.open = size > ClosedBottomStrip+0.5
		r.liveSize = size
	} else {
		if size < PanelMinSize {
			size = PanelMinSize
		}
		max := d.maxDockSize(d.dockPlacement)
		if max > 0 && size > max {
			size = max
		}
		r.size = size
		r.liveSize = size
		r.open = true
	}
	d.changed(w)
}

// maxDockSize is the room left for a dock beside the center and opposite dock.
func (d *DockArea) maxDockSize(placement string) float32 {
	areaW := d.areaBounds.Size.Width.AsF32()
	areaH := d.areaBounds.Size.Height.AsF32()
	switch placement {
	case DockLeft:
		opposite := float32(0)
		if r := d.docks[DockRight]; r != nil && r.open {
			opposite = r.size
		}
		return areaW - PanelMinSize - opposite
	case DockRight:
		opposite := float32(0)
		if r := d.docks[DockLeft]; r != nil && r.open {
			opposite = r.size
		}
		return areaW - PanelMinSize - opposite
	case DockBottom:
		return areaH - PanelMinSize
	}
	return 0
}

// leftTopGroup returns the left-most, top-most tab group.
func leftTopGroup(n *PaneNode) *PaneNode {
	if n == nil {
		return nil
	}
	if n.Kind == PaneTabs {
		return n
	}
	for _, c := range n.Children {
		if g := leftTopGroup(c); g != nil {
			return g
		}
	}
	return nil
}

// rightTopGroup returns the right-most, top-most tab group.
func rightTopGroup(n *PaneNode) *PaneNode {
	if n == nil {
		return nil
	}
	if n.Kind == PaneTabs {
		return n
	}
	var child *PaneNode
	if n.Axis == Vertical {
		if len(n.Children) > 0 {
			child = n.Children[0]
		}
	} else {
		if len(n.Children) > 0 {
			child = n.Children[len(n.Children)-1]
		}
	}
	return rightTopGroup(child)
}

// renderTabs renders one tab group.
func (d *DockArea) renderTabs(w *gpui.Window, node *PaneNode, placement string, zoomed, collapsed bool) *elements.Div {
	t := themed(w)
	group := elements.NewDiv()
	group.ID(idFor("dock-group", int(node.ID)))
	gs := group.StyleRef()
	gs.FlexCol()
	gs.W_Full()
	gs.H_Full()
	gs.MinW_0()
	gs.MinH_0()
	gs.OverflowHidden()
	gs.Relative()
	gs.BgColor(t.PanelBackground)

	group.OnPrepaint(func(w *gpui.Window) {
		d.groupBounds[node.ID] = w.ElementBounds(group)
	})
	group.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
		d.focusedNode = node.ID
		w.Focus(d.focus)
	})

	// Leading dock toggles. Left and right docks put their affordance in the
	// center's top groups; the bottom dock hosts its own.
	leftToggle := false
	rightToggle := false
	bottomToggle := false
	if !zoomed && d.toggleVisible {
		if placement == DockCenter {
			if r := d.docks[DockLeft]; r != nil && r.collapsible && !r.tree.Empty() {
				if g := leftTopGroup(d.center.Root); g != nil && g.ID == node.ID {
					leftToggle = true
				}
			}
			if r := d.docks[DockRight]; r != nil && r.collapsible && !r.tree.Empty() {
				if g := rightTopGroup(d.center.Root); g != nil && g.ID == node.ID {
					rightToggle = true
				}
			}
		} else if placement == DockBottom {
			if r := d.docks[DockBottom]; r != nil && r.collapsible && !r.tree.Empty() {
				if g := leftTopGroup(r.tree.Root); g != nil && g.ID == node.ID {
					bottomToggle = true
				}
			}
		}
	}

	bar := elements.NewDiv()
	bar.ID(idFor("dock-tab-bar", int(node.ID)))
	bs := bar.StyleRef()
	bs.Flex()
	bs.ItemsCenter()
	bs.FlexNone()
	barHeight := float32(dockTabBarHeight)
	if collapsed {
		barHeight = ClosedBottomStrip
	}
	bs.H(px(barHeight))
	bs.Px(def(6))
	bs.SetGap(def(2))
	bs.BgColor(t.TabBarBackground)
	bs.SetBorderColor(t.Border)
	bs.BorderB(abs(1))

	if leftToggle {
		bar.Child(d.renderDockToggle(w, DockLeft))
	}
	if bottomToggle {
		bar.Child(d.renderDockToggle(w, DockBottom))
	}

	// Tabs scroll horizontally; the leading and trailing controls do not.
	strip := elements.NewDiv()
	strip.ID(idFor("dock-tab-strip", int(node.ID)))
	ss := strip.StyleRef()
	ss.Flex()
	ss.ItemsCenter()
	ss.Flex1()
	ss.MinW_0()
	ss.H_Full()
	ss.OverflowXScroll()
	ss.SetGap(def(2))
	scroll := d.tabScroll[node.ID]
	if scroll == nil {
		scroll = elements.NewScrollHandle()
		d.tabScroll[node.ID] = scroll
	}
	strip.TrackScroll(scroll)
	// A plain wheel only has vertical lines. Over a one-axis strip they pan it
	// sideways, the behavior of the upstream tab bar's scroll mask.
	strip.OnScroll(func(e platform.ScrollEvent, w *gpui.Window) {
		delta := e.Delta.PixelDelta(geometry.Px(20))
		if e.Modifiers.Shift && delta.X.AsF32() == 0 && delta.Y.AsF32() != 0 {
			delta = geometry.Point[geometry.Pixels]{X: delta.Y, Y: geometry.Px(0)}
		}
		dx := -delta.X.AsF32()
		if dx == 0 {
			dx = -delta.Y.AsF32()
		}
		if dx != 0 {
			scroll.ScrollLeftBy(dx)
			w.Refresh()
		}
	})
	if d.emptyHoverNode == node.ID {
		ss.BgColor(t.DragBorder.Opacity(0.2))
	}
	visible := d.visiblePanels(node)
	displayed := d.displayedPanel(node)
	for _, ix := range visible {
		panel := node.Panels[ix]
		strip.Child(d.renderTab(w, node, panel, ix, panel == displayed, placement, collapsed))
	}

	// The strip past the last tab accepts a drop too, so a panel can move to
	// the end of a bar instead of onto a specific tab. A panel from this same
	// group lands in its final slot; one from elsewhere is appended.
	if !collapsed && !d.isLocked(placement) && d.zoomNode == 0 {
		strip.OnMouseMove(func(_ platform.MouseMoveEvent, w *gpui.Window) {
			d.trackEmptyTabBar(node, w)
		})
		strip.OnDrop(func(payload any, w *gpui.Window) {
			drag, ok := payload.(dockDrag)
			if !ok {
				return
			}
			if d.zoomNode != 0 {
				return
			}
			// Only the strip past the last tab is a drop target. Drops on a
			// tab were already consumed by that tab's own handler.
			if !d.pastLastTab(node, w) {
				return
			}
			d.emptyHoverNode = 0
			d.hoverActive = false
			// A panel dropped past its own last tab lands in the final slot;
			// one from elsewhere is appended. Neither activates the arrival.
			ix := -1
			if drag.source == node.ID {
				ix = len(node.Panels) - 1
			}
			d.moveDraggedPanel(drag.panel, drag.source, TabsTarget(node.ID, ix, false), w)
		})
	}
	bar.Child(strip)

	// Trailing controls: zoom, right dock toggle.
	if !collapsed {
		if p := d.panels[displayed]; p != nil && p.zoomable() {
			bar.Child(d.renderZoomControl(w, node, placement, zoomed))
		}
	}
	if !collapsed && rightToggle {
		bar.Child(d.renderDockToggle(w, DockRight))
	}

	group.Child(bar)
	if collapsed {
		return group
	}

	content := elements.NewDiv()
	content.ID(idFor("dock-content", int(node.ID)))
	cs := content.StyleRef()
	cs.Flex1()
	cs.MinW_0()
	cs.MinH_0()
	cs.Relative()
	cs.OverflowHidden()
	cs.BgColor(t.Background)

	if displayed != 0 {
		if p := d.panels[displayed]; p != nil && p.Content != nil {
			if body := p.Content(w); body != nil {
				bodyWrap := elements.NewDiv()
				bw := bodyWrap.StyleRef()
				bw.W_Full()
				bw.H_Full()
				bw.MinW_0()
				bw.MinH_0()
				bodyWrap.Child(body)
				content.Child(bodyWrap)
			}
		}
	}

	// Drop handling for the content area (split placements). Like the tab
	// strip, any unlocked group accepts a drop; only the drag source rules
	// depend on the group's own panel count.
	if !zoomed && !d.isLocked(placement) {
		content.OnMouseMove(func(ev platform.MouseMoveEvent, w *gpui.Window) {
			d.trackGroupPointer(node, w)
		})
		content.OnHover(func(hovered bool, w *gpui.Window) {
			if !hovered && d.hoverNode == node.ID {
				d.hoverActive = false
				w.Refresh()
			}
		})
		content.OnDrop(func(payload any, w *gpui.Window) {
			d.dropOnGroup(payload, node, placement, w)
		})
	}

	if d.hoverActive && d.hoverNode == node.ID && d.zoomNode == 0 {
		content.Child(d.dropOverlay(w, d.hoverPlacement))
	}
	group.Child(content)
	return group
}

// renderTab renders one tab header.
func (d *DockArea) renderTab(w *gpui.Window, node *PaneNode, panel PanelID, ix int, active bool, placement string, collapsed bool) *elements.Div {
	t := themed(w)
	p := d.panels[panel]
	header := elements.NewDiv()
	header.ID(idFor("dock-tab", fmt.Sprintf("%d-%d", node.ID, ix)))
	header.OnPrepaint(func(w *gpui.Window) {
		d.lastTabs[node.ID] = header
	})
	hs := header.StyleRef()
	hs.Flex()
	hs.ItemsCenter()
	hs.FlexNone()
	hs.SetGap(def(6))
	hs.Px(def(10))
	hs.H_Full()
	hs.CursorPointer()
	hs.RoundedT(abs(4))
	fg := t.TabForeground
	if active && !collapsed {
		hs.BgColor(t.TabActiveBackground)
		fg = t.TabActiveForeground
	} else {
		hs.BgColor(t.TabBackground)
		header.Hover(func(h *style.StyleRefinement) {
			h.BgColor(t.ListHoverBackground)
		})
	}
	if p != nil && p.Icon != "" {
		header.Child(icons.Svg(icons.IconName(p.Icon), 14, fg))
	}
	title := p.Title
	if title == "" && p != nil {
		title = p.name()
	}
	label := elements.NewDiv()
	ls := label.StyleRef()
	ls.TextColor(fg)
	ls.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	ls.MaxW(px(220))
	ls.OverflowHidden()
	ls.WhitespaceNowrap()
	label.Child(elements.NewText(title))
	header.Child(label)

	// Close only when the panel and group rules allow it: the panel must
	// opt in, and the group must be draggable — or, when the host enabled
	// SetCloseLoneTab, the group is alone with its single tab (hosts such
	// as editors close the last panel into an empty state). Dragging
	// keeps the stricter rule below.
	groupDraggable := !collapsed && d.zoomNode == 0 && d.groupDraggable(node, placement)
	tabClosable := groupDraggable || (d.closeLoneTab && !collapsed && d.zoomNode == 0 && d.groupAlone(node.ID))
	if p != nil && p.Closable && tabClosable {
		close := elements.NewDiv()
		close.ID(idFor("dock-tab-close", fmt.Sprintf("%d-%d", node.ID, ix)))
		cls := close.StyleRef()
		cls.Flex()
		cls.ItemsCenter()
		cls.JustifyCenter()
		cls.FlexNone()
		cls.Rounded(abs(4))
		cls.CursorPointer()
		close.Size(px(16), px(16))
		close.Hover(func(h *style.StyleRefinement) {
			h.BgColor(t.SecondaryBackground)
		})
		close.Child(icons.Svg(icons.IconX, 12, t.MutedForeground))
		close.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			d.ClosePanel(panel, w)
		})
		header.Child(close)
	}

	// A tab drag carries the panel; a group with a single visible panel has
	// nowhere to rearrange within itself. Locked, collapsed and zoomed groups
	// neither drag nor accept drops.
	if groupDraggable {
		header.OnDragStart(func(w *gpui.Window) any {
			d.focusedNode = node.ID
			dragTitle := title
			return dockDrag{panel: panel, source: node.ID, title: dragTitle}
		})
	}
	if !collapsed && !d.isLocked(placement) && d.zoomNode == 0 {
		header.OnMouseMove(func(_ platform.MouseMoveEvent, w *gpui.Window) {
			if d.emptyHoverNode == node.ID {
				d.emptyHoverNode = 0
				w.Refresh()
			}
		})
		header.OnDrop(func(payload any, w *gpui.Window) {
			drag, ok := payload.(dockDrag)
			if !ok {
				return
			}
			if d.zoomNode != 0 || d.isLocked(placement) {
				return
			}
			d.hoverActive = false
			d.emptyHoverNode = 0
			d.moveDraggedPanel(drag.panel, drag.source, TabsTarget(node.ID, ix, true), w)
		})
	}

	header.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		d.focusedNode = node.ID
		w.Focus(d.focus)
		tree := d.treeWithNode(node.ID)
		if tree == nil {
			return
		}
		if tree.SetActive(node.ID, ix).Changed {
			d.changed(w)
		}
		// Clicking the strip of a collapsed bottom dock opens it again.
		if collapsed && placement == DockBottom {
			if r := d.docks[DockBottom]; r != nil {
				r.open = true
				d.changed(w)
			}
		}
	})
	return header
}

// pastLastTab reports whether the pointer is past the right edge of the last
// rendered tab, the region upstream calls the tab bar's empty space. With no
// measured tab it is not a target, so a drop during the first paint is ignored
// rather than guessed.
func (d *DockArea) pastLastTab(node *PaneNode, w *gpui.Window) bool {
	// With every tab hidden the whole bar is empty space, exactly as upstream
	// renders its trailing drop target.
	if len(d.visiblePanels(node)) == 0 {
		return true
	}
	last := d.lastTabs[node.ID]
	if last == nil {
		return false
	}
	b := w.ElementBounds(last)
	if b.Size.Width.AsF32() <= 0 {
		return false
	}
	return w.MousePosition().X >= b.Origin.X.Add(b.Size.Width)
}

// trackEmptyTabBar highlights the tab strip's trailing empty space while a tab
// is dragged over it. The pointer counts as past the tabs once it is right of
// the last tab header, so hovering a tab leaves the strip unhighlighted.
func (d *DockArea) trackEmptyTabBar(node *PaneNode, w *gpui.Window) {
	drag := w.ActiveDrag()
	if drag == nil {
		if d.emptyHoverNode == node.ID {
			d.emptyHoverNode = 0
			w.Refresh()
		}
		return
	}
	if _, ok := drag.Payload.(dockDrag); !ok {
		return
	}
	past := d.pastLastTab(node, w)
	if past && d.emptyHoverNode != node.ID {
		d.emptyHoverNode = node.ID
		d.hoverActive = false
		w.Refresh()
	} else if !past && d.emptyHoverNode == node.ID {
		d.emptyHoverNode = 0
		w.Refresh()
	}
}

// renderDockToggle renders a dock collapse/expand affordance.
func (d *DockArea) renderDockToggle(w *gpui.Window, placement string) *elements.Div {
	t := themed(w)
	btn := elements.NewDiv()
	btn.ID(idFor("dock-toggle", placement))
	bs := btn.StyleRef()
	bs.Flex()
	bs.ItemsCenter()
	bs.JustifyCenter()
	bs.FlexNone()
	bs.SetSize(px(20), px(20))
	bs.Rounded(abs(4))
	bs.CursorPointer()
	btn.Hover(func(h *style.StyleRefinement) {
		h.BgColor(t.SecondaryBackground)
	})
	open := d.IsDockOpen(placement)
	var icon icons.IconName
	switch placement {
	case DockLeft:
		icon = icons.IconPanelLeft
		if !open {
			icon = icons.IconPanelLeftOpen
		}
	case DockRight:
		icon = icons.IconPanelRight
		if !open {
			icon = icons.IconPanelRightOpen
		}
	case DockBottom:
		icon = icons.IconPanelBottom
		if !open {
			icon = icons.IconPanelBottomOpen
		}
	default:
		return elements.NewDiv()
	}
	btn.Child(icons.Svg(icon, 14, t.MutedForeground))
	btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		d.ToggleDock(placement, w)
	})
	return btn
}

// renderZoomControl renders the group's zoom affordance.
func (d *DockArea) renderZoomControl(w *gpui.Window, node *PaneNode, placement string, zoomed bool) *elements.Div {
	t := themed(w)
	btn := elements.NewDiv()
	btn.ID(idFor("dock-zoom", int(node.ID)))
	bs := btn.StyleRef()
	bs.Flex()
	bs.ItemsCenter()
	bs.JustifyCenter()
	bs.FlexNone()
	bs.SetSize(px(20), px(20))
	bs.Rounded(abs(4))
	bs.CursorPointer()
	btn.Hover(func(h *style.StyleRefinement) {
		h.BgColor(t.SecondaryBackground)
	})
	icon := icons.IconMaximize
	if zoomed {
		icon = icons.IconMinimize
	}
	btn.Child(icons.Svg(icon, 14, t.MutedForeground))
	btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		d.ToggleZoom(node.ID, w)
	})
	return btn
}

// trackGroupPointer records which drop zone the pointer is over. It only does
// so while a dock tab is being dragged; hovering content otherwise leaves the
// area alone.
func (d *DockArea) trackGroupPointer(node *PaneNode, w *gpui.Window) {
	drag := w.ActiveDrag()
	if drag == nil {
		if d.hoverActive {
			d.hoverActive = false
			w.Refresh()
		}
		return
	}
	if _, ok := drag.Payload.(dockDrag); !ok {
		return
	}
	b := d.groupBounds[node.ID]
	if b.Size.Width.AsF32() <= 0 || b.Size.Height.AsF32() <= 0 {
		return
	}
	pos := w.MousePosition()
	fx := (pos.X.AsF32() - b.Origin.X.AsF32()) / b.Size.Width.AsF32()
	fy := (pos.Y.AsF32() - b.Origin.Y.AsF32()) / b.Size.Height.AsF32()
	var p Placement
	switch {
	case fx < DropZoneFraction:
		p = PlacementLeft
	case fx > 1-DropZoneFraction:
		p = PlacementRight
	case fy < DropZoneFraction:
		p = PlacementTop
	case fy > 1-DropZoneFraction:
		p = PlacementBottom
	default:
		p = PlacementCenter
	}
	if d.hoverNode != node.ID || d.hoverPlacement != p || !d.hoverActive {
		d.hoverNode = node.ID
		d.hoverPlacement = p
		d.hoverActive = true
		w.Refresh()
	}
}

// dropOnGroup resolves a content-area drop.
func (d *DockArea) dropOnGroup(payload any, node *PaneNode, placement string, w *gpui.Window) {
	drag, ok := payload.(dockDrag)
	if !ok {
		return
	}
	if d.zoomNode != 0 || d.isLocked(placement) {
		return
	}
	targetPlacement := d.hoverPlacement
	if d.hoverNode != node.ID || !d.hoverActive {
		targetPlacement = PlacementCenter
	}
	// Dropping back onto your own group in the center is a no-op unless the
	// group has more than itself and is being split out.
	if drag.source == node.ID && targetPlacement == PlacementCenter {
		return
	}
	if drag.source == node.ID && len(node.Panels) == 1 {
		if targetPlacement == PlacementCenter {
			return
		}
	}
	d.hoverActive = false
	d.emptyHoverNode = 0
	d.moveDraggedPanel(drag.panel, drag.source, SplitTarget(node.ID, targetPlacement, 0), w)
}

// dropOverlay paints the half of the group the pointer is over.
func (d *DockArea) dropOverlay(w *gpui.Window, placement Placement) *elements.Div {
	t := themed(w)
	ov := elements.NewDiv()
	st := ov.StyleRef()
	st.Absolute()
	st.SetBorderColor(t.DragBorder)
	st.BgColor(t.DragBorder.Opacity(0.15))
	switch placement {
	case PlacementLeft:
		st.Left(px(0))
		st.Top(px(0))
		st.W(pct(0.5))
		st.H_Full()
		st.BorderR(abs(2))
	case PlacementRight:
		st.Right(px(0))
		st.Top(px(0))
		st.W(pct(0.5))
		st.H_Full()
		st.BorderL(abs(2))
	case PlacementTop:
		st.Left(px(0))
		st.Top(px(0))
		st.W_Full()
		st.H(pct(0.5))
		st.BorderB(abs(2))
	case PlacementBottom:
		st.Left(px(0))
		st.Bottom(px(0))
		st.W_Full()
		st.H(pct(0.5))
		st.BorderT(abs(2))
	default:
		st.Left(px(0))
		st.Top(px(0))
		st.W_Full()
		st.H_Full()
		st.Border(abs(2))
	}
	return ov
}
