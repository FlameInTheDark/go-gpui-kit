package component

import (
	"encoding/json"
	"fmt"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

const (
	// PanelMinSize is the smallest usable dock or panel extent.
	PanelMinSize float32 = 100
	// ClosedBottomStrip is the height a closed bottom dock keeps so its tab
	// strip stays reachable.
	ClosedBottomStrip float32 = 29
	// SplitterThickness is the grip size between dock regions and split
	// children.
	SplitterThickness float32 = 4
	// DropZoneFraction is the fraction of an edge that resolves to a split
	// drop instead of the center.
	DropZoneFraction float32 = 0.35
)

// DockPanel describes a host panel the dock can place. A panel is registered
// with DockArea.RegisterPanel, then placed through a tree edit or AddPanel.
type DockPanel struct {
	// ID identifies the panel. RegisterPanel allocates one when zero.
	ID PanelID
	// Name is the persisted panel name. It defaults to Title.
	Name string
	// Title is the tab label.
	Title string
	// Icon is an optional lucide icon name.
	Icon string
	// Closable shows a close button on the tab (subject to the group rules).
	Closable bool
	// Hidden keeps the panel in the tree but out of the tab list.
	Hidden bool
	// Content builds the panel body. It is called every frame for the
	// displayed panel only.
	Content func(w *gpui.Window) gpui.Element
	// OnActivate and OnDeactivate track the displayed panel.
	OnActivate   func(w *gpui.Window)
	OnDeactivate func(w *gpui.Window)
	// Zoomable reports whether the tab group may zoom this panel (default
	// true when nil).
	Zoomable func() bool
}

func (p *DockPanel) name() string {
	if p == nil {
		return ""
	}
	if p.Name != "" {
		return p.Name
	}
	return p.Title
}

func (p *DockPanel) zoomable() bool {
	if p == nil {
		return false
	}
	if p.Zoomable == nil {
		return true
	}
	return p.Zoomable()
}

// dockRegion is the runtime state of one dock.
type dockRegion struct {
	placement   string
	tree        *PaneTree
	size        float32
	liveSize    float32
	open        bool
	collapsible bool
	locked      bool
}

func newDockRegion(placement string) *dockRegion {
	return &dockRegion{
		placement:   placement,
		tree:        NewPaneTree(RootKindAny),
		size:        PanelMinSize * 2,
		open:        true,
		collapsible: true,
	}
}

// dockDrag is the drag payload of a tab.
type dockDrag struct {
	panel  PanelID
	source NodeID
	title  string
}

// String gives the drag chip its label.
func (d dockDrag) String() string {
	if d.title == "" {
		return "panel"
	}
	return d.title
}

// DockArea is a workspace container: a center area with optional left, right
// and bottom docks, each holding a resizable tree of tab groups.
type DockArea struct {
	width  float32
	height float32
	root   *elements.Div

	panels     map[PanelID]*DockPanel
	panelOrder []PanelID

	center *PaneTree
	docks  map[string]*dockRegion

	version    int
	hasVersion bool

	onLayoutChanged func(w *gpui.Window)
	onPanelRemoved  func(panel PanelID, w *gpui.Window)

	// zoom is a container-level state: the group node and the region it
	// lives in.
	zoomNode      NodeID
	zoomPlacement string
	focusedNode   NodeID

	// active tracking
	displayed   map[NodeID]PanelID
	panelActive map[PanelID]bool

	// measured sizes per split, captured each prepaint
	measured map[NodeID][]float32

	// layout bookkeeping for interactive drags
	areaBounds  geometry.Bounds[geometry.Pixels]
	groupBounds map[NodeID]geometry.Bounds[geometry.Pixels]
	splitEls    map[NodeID][]*elements.Div

	// pane splitter drag
	dragging   bool
	dragTree   *PaneTree
	dragNode   *PaneNode
	dragIndex  int
	dragStartX float32
	dragStartY float32
	dragSizeA  float32
	dragSizeB  float32

	// dock resize drag
	dockDragging  bool
	dockPlacement string
	dockStartX    float32
	dockStartY    float32
	dockStartSize float32
	dockMoved     bool

	// pointer state over a tab group during a drag
	hoverNode      NodeID
	hoverPlacement Placement
	hoverActive    bool

	// emptyHoverNode marks the tab bar whose empty trailing space is the
	// current drop target during a tab drag.
	emptyHoverNode NodeID
	// lastTabs records the last rendered tab header per group, so a drag
	// position can be compared against the end of the tab list.
	lastTabs map[NodeID]*elements.Div
	// tabScroll keeps the horizontal offset of each group's tab strip. A
	// plain mouse wheel's vertical lines scroll it sideways, matching the
	// upstream tab bar.
	tabScroll map[NodeID]*elements.ScrollHandle

	// focus receives the dock-area shortcuts (shift-escape, ctrl-w).
	focus gpui.FocusHandle

	// toggleVisible controls the leading dock toggle affordances.
	toggleVisible bool

	// closeLoneTab lets a lone group with a single visible panel show
	// its tab close button (hosts that can close the last panel into an
	// empty state, e.g. editors). Opt-in; dragging keeps the stricter
	// lone-group rule regardless.
	closeLoneTab bool
}

// NewDockArea creates an empty dock area with a center and no side docks.
func NewDockArea() *DockArea {
	return &DockArea{
		center:        NewPaneTree(RootKindSplit),
		docks:         map[string]*dockRegion{},
		panels:        map[PanelID]*DockPanel{},
		displayed:     map[NodeID]PanelID{},
		panelActive:   map[PanelID]bool{},
		measured:      map[NodeID][]float32{},
		splitEls:      map[NodeID][]*elements.Div{},
		groupBounds:   map[NodeID]geometry.Bounds[geometry.Pixels]{},
		lastTabs:      map[NodeID]*elements.Div{},
		tabScroll:     map[NodeID]*elements.ScrollHandle{},
		focus:         gpui.NewFocusHandle(),
		toggleVisible: true,
	}
}

// Width fixes the dock width in logical pixels (default: fill parent).
func (d *DockArea) Width(v float32) *DockArea { d.width = v; return d }

// Height fixes the dock height in logical pixels (default: fill parent).
func (d *DockArea) Height(v float32) *DockArea { d.height = v; return d }

// Version sets the layout version written by Dump.
func (d *DockArea) Version(v int) *DockArea {
	d.version = v
	d.hasVersion = true
	return d
}

// OnLayoutChanged registers the handler fired after every tree or dock change.
func (d *DockArea) OnLayoutChanged(f func(w *gpui.Window)) *DockArea {
	d.onLayoutChanged = f
	return d
}

// OnPanelRemoved registers the handler fired after a panel leaves the area.
func (d *DockArea) OnPanelRemoved(f func(panel PanelID, w *gpui.Window)) *DockArea {
	d.onPanelRemoved = f
	return d
}

// RegisterPanel adds a panel to the registry and returns its id.
func (d *DockArea) RegisterPanel(p *DockPanel) PanelID {
	if p == nil {
		return 0
	}
	if p.ID == 0 {
		p.ID = NewPanelID()
	}
	if _, exists := d.panels[p.ID]; !exists {
		d.panelOrder = append(d.panelOrder, p.ID)
	}
	d.panels[p.ID] = p
	return p.ID
}

// UnregisterPanel removes a panel from the registry. It does not touch the
// trees.
func (d *DockArea) UnregisterPanel(id PanelID) {
	if _, ok := d.panels[id]; !ok {
		return
	}
	delete(d.panels, id)
	delete(d.panelActive, id)
	for i, p := range d.panelOrder {
		if p == id {
			d.panelOrder = append(d.panelOrder[:i], d.panelOrder[i+1:]...)
			break
		}
	}
}

// Panel returns a registered panel.
func (d *DockArea) Panel(id PanelID) *DockPanel { return d.panels[id] }

// Panels returns every registered panel id in registration order.
func (d *DockArea) Panels() []PanelID {
	return append([]PanelID(nil), d.panelOrder...)
}

// Center returns the center tree.
func (d *DockArea) Center() *PaneTree { return d.center }

// SetCenter replaces the center tree.
func (d *DockArea) SetCenter(tree *PaneTree) *DockArea {
	if tree == nil {
		tree = NewPaneTree(RootKindSplit)
	}
	tree.RootKind = RootKindSplit
	tree.Normalize()
	d.center = tree
	return d
}

// DockTree returns a dock's tree, or nil when the dock does not exist.
func (d *DockArea) DockTree(placement string) *PaneTree {
	if r := d.docks[placement]; r != nil {
		return r.tree
	}
	return nil
}

// SetDock creates or replaces a dock and sets its size. An existing dock keeps
// its open state, collapsible/locked flags and, when size is zero, its size.
func (d *DockArea) SetDock(placement string, tree *PaneTree, size float32) *DockArea {
	if placement == DockCenter {
		return d.SetCenter(tree)
	}
	if tree == nil {
		tree = NewPaneTree(RootKindAny)
	}
	tree.RootKind = RootKindAny
	tree.Normalize()
	r := d.docks[placement]
	if r == nil {
		r = newDockRegion(placement)
		d.docks[placement] = r
		r.size = size
		if r.size <= 0 {
			r.size = PanelMinSize * 2
		}
	}
	r.tree = tree
	if size > 0 {
		r.size = size
	}
	return d
}

// RemoveDock removes a side dock, its panels, and its state.
func (d *DockArea) RemoveDock(placement string, w *gpui.Window) {
	if placement == DockCenter {
		return
	}
	r := d.docks[placement]
	if r == nil {
		return
	}
	var removed []PanelID
	if r.tree != nil {
		removed = r.tree.Panels()
	}
	delete(d.docks, placement)
	for _, p := range removed {
		d.UnregisterPanel(p)
	}
	for _, p := range removed {
		if d.onPanelRemoved != nil {
			d.onPanelRemoved(p, w)
		}
	}
	d.clearZoomIfMissing()
	d.changed(w)
}

// SetDockSize sets the dock extent, floored at PanelMinSize.
func (d *DockArea) SetDockSize(placement string, size float32) {
	r := d.docks[placement]
	if r == nil || placement == DockCenter {
		return
	}
	if size < PanelMinSize {
		size = PanelMinSize
	}
	r.size = size
	r.liveSize = size
}

// DockSize returns the dock's current extent.
func (d *DockArea) DockSize(placement string) float32 {
	if r := d.docks[placement]; r != nil {
		return r.size
	}
	return 0
}

// IsDockOpen reports whether the dock is expanded.
func (d *DockArea) IsDockOpen(placement string) bool {
	if r := d.docks[placement]; r != nil {
		return r.open
	}
	return false
}

// IsDockCollapsible reports whether a dock can be collapsed.
func (d *DockArea) IsDockCollapsible(placement string) bool {
	r := d.docks[placement]
	return r != nil && r.collapsible
}

// SetDockCollapsible sets whether the dock can be collapsed.
func (d *DockArea) SetDockCollapsible(placement string, v bool) {
	if r := d.docks[placement]; r != nil {
		r.collapsible = v
	}
}

// ToggleButtonVisible reports whether dock toggle affordances are drawn.
func (d *DockArea) ToggleButtonVisible() bool { return d.toggleVisible }

// SetToggleButtonVisible shows or hides every dock toggle affordance.
func (d *DockArea) SetToggleButtonVisible(v bool) { d.toggleVisible = v }

// CloseLoneTab reports whether lone single-tab groups show close buttons.
func (d *DockArea) CloseLoneTab() bool { return d.closeLoneTab }

// SetCloseLoneTab enables close buttons on the sole tab of a lone group
// (which otherwise hides them because the group cannot drag).
func (d *DockArea) SetCloseLoneTab(v bool) { d.closeLoneTab = v }

// IsDockLocked reports whether the dock's tabs are locked in place.
func (d *DockArea) IsDockLocked(placement string) bool {
	r := d.docks[placement]
	return r != nil && r.locked
}

// SetDockLocked locks or unlocks a dock's tabs.
func (d *DockArea) SetDockLocked(placement string, v bool) {
	if r := d.docks[placement]; r != nil {
		r.locked = v
	}
}

// ToggleDock flips a dock between expanded and collapsed.
func (d *DockArea) ToggleDock(placement string, w *gpui.Window) {
	r := d.docks[placement]
	if r == nil || placement == DockCenter || !r.collapsible {
		return
	}
	r.open = !r.open
	if r.open && r.size < PanelMinSize {
		r.size = PanelMinSize
	}
	d.changed(w)
}

// AddPanel places a registered panel in a region, creating the dock when
// needed.
func (d *DockArea) AddPanel(panel PanelID, placement string, w *gpui.Window) {
	if d.panels[panel] == nil {
		return
	}
	d.adoptAllSizes()
	if placement == DockCenter {
		if tabs := d.center.FirstTabs(); tabs != nil {
			d.center.InsertPanel(panel, TabsTarget(tabs.ID, -1, true))
		} else {
			d.center.InsertPanel(panel, SplitTarget(d.center.Root.ID, PlacementRight, 0))
		}
		d.changed(w)
		return
	}
	r := d.docks[placement]
	if r == nil {
		r = newDockRegion(placement)
		d.docks[placement] = r
	}
	if tabs := r.tree.FirstTabs(); tabs != nil {
		r.tree.InsertPanel(panel, TabsTarget(tabs.ID, -1, true))
	} else {
		r.tree.InsertPanel(panel, SplitTarget(r.tree.Root.ID, PlacementRight, 0))
		r.tree.Normalize()
	}
	r.open = true
	if r.size < PanelMinSize {
		r.size = PanelMinSize * 2
	}
	d.changed(w)
}

// AddPanelToCenter places a panel in the center.
func (d *DockArea) AddPanelToCenter(panel PanelID, w *gpui.Window) {
	d.AddPanel(panel, DockCenter, w)
}

// AddPanelToDock places a panel in the named dock.
func (d *DockArea) AddPanelToDock(panel PanelID, placement string, w *gpui.Window) {
	d.AddPanel(panel, placement, w)
}

// MovePanel moves a panel to an insert target in any of the area's trees.
func (d *DockArea) MovePanel(panel PanelID, target InsertTarget, w *gpui.Window) {
	src := d.treeContaining(panel)
	dst := d.treeWithNode(target.Node)
	if src == nil || dst == nil {
		return
	}
	if src == dst {
		src.MovePanel(panel, target)
	} else {
		src.RemovePanel(panel)
		dst.InsertPanel(panel, target)
	}
	d.clearZoomIfMissing()
	d.changed(w)
}

// moveDraggedPanel completes a tab drag. The drag carries the group the tab
// was lifted from, so that copy is the one that moves even if the host
// happens to have registered the same panel id in more than one region.
func (d *DockArea) moveDraggedPanel(panel PanelID, sourceNode NodeID, target InsertTarget, w *gpui.Window) {
	dst := d.treeWithNode(target.Node)
	if dst == nil {
		return
	}
	src := d.treeWithNode(sourceNode)
	if src == nil || !src.ContainsPanel(panel) {
		src = d.treeContaining(panel)
	}
	if src == nil {
		return
	}
	if src == dst {
		src.MovePanel(panel, target)
	} else {
		src.RemovePanel(panel)
		dst.InsertPanel(panel, target)
	}
	d.clearZoomIfMissing()
	d.changed(w)
}

// ClosePanel removes a panel from the layout and the registry.
func (d *DockArea) ClosePanel(panel PanelID, w *gpui.Window) {
	tree := d.treeContaining(panel)
	if tree == nil {
		return
	}
	tree.RemovePanel(panel)
	d.UnregisterPanel(panel)
	d.clearZoomIfMissing()
	if d.onPanelRemoved != nil {
		d.onPanelRemoved(panel, w)
	}
	d.changed(w)
}

// ZoomedNode returns the zoomed group id, or 0.
func (d *DockArea) ZoomedNode() NodeID { return d.zoomNode }

// ToggleZoom toggles zoom on a group.
func (d *DockArea) ToggleZoom(node NodeID, w *gpui.Window) {
	if node == 0 {
		return
	}
	if d.zoomNode == node {
		d.zoomNode = 0
		d.zoomPlacement = ""
		d.changed(w)
		return
	}
	if d.zoomNode != 0 {
		return
	}
	tree, placement := d.treeWithNodeAndPlacement(node)
	n := tree.FindNode(node)
	if n == nil || n.Kind != PaneTabs {
		return
	}
	displayed := d.displayedPanel(n)
	if p := d.panels[displayed]; !p.zoomable() {
		return
	}
	d.zoomNode = node
	d.zoomPlacement = placement
	d.changed(w)
}

// ToggleZoomActive toggles zoom on the focused group (the center's first
// group by default).
func (d *DockArea) ToggleZoomActive(w *gpui.Window) {
	node := d.focusedNode
	if node == 0 {
		if tabs := d.center.FirstTabs(); tabs != nil {
			node = tabs.ID
		}
	}
	d.ToggleZoom(node, w)
}

// handleShortcut applies the dock-area key bindings: shift-escape toggles the
// zoom of the focused group and ctrl-w closes its displayed panel.
func (d *DockArea) handleShortcut(ev platform.KeyDownEvent, w *gpui.Window) {
	ks := ev.Keystroke
	switch {
	case ks.Key == "escape" && ks.Modifiers.Shift:
		d.ToggleZoomActive(w)
	case ks.Key == "w" && ks.Modifiers.Control:
		d.CloseFocusedPanel(w)
	}
}

// CloseFocusedPanel closes the displayed panel of the focused group.
func (d *DockArea) CloseFocusedPanel(w *gpui.Window) {
	node := d.focusedNode
	if node == 0 {
		if tabs := d.center.FirstTabs(); tabs != nil {
			node = tabs.ID
		}
	}
	tree := d.treeWithNode(node)
	if tree == nil {
		return
	}
	group := tree.FindNode(node)
	if group == nil || group.Kind != PaneTabs {
		return
	}
	panel := d.displayedPanel(group)
	if panel == 0 || !d.panelClosable(panel) {
		return
	}
	d.ClosePanel(panel, w)
}

// FocusedNode returns the group that last received a click.
func (d *DockArea) FocusedNode() NodeID { return d.focusedNode }

// Dump returns the persisted state of the whole area.
func (d *DockArea) Dump() DockAreaState {
	d.adoptAllSizes()
	state := DockAreaState{
		Center: d.dumpTree(d.center),
	}
	if d.hasVersion {
		v := d.version
		state.Version = &v
	}
	if r := d.docks[DockLeft]; r != nil && r.tree != nil {
		state.LeftDock = &DockState{Panel: d.dumpTree(r.tree), Placement: DockLeft, Size: r.size, Open: r.open}
	}
	if r := d.docks[DockRight]; r != nil && r.tree != nil {
		state.RightDock = &DockState{Panel: d.dumpTree(r.tree), Placement: DockRight, Size: r.size, Open: r.open}
	}
	if r := d.docks[DockBottom]; r != nil && r.tree != nil {
		state.BottomDock = &DockState{Panel: d.dumpTree(r.tree), Placement: DockBottom, Size: r.size, Open: r.open}
	}
	return state
}

func (d *DockArea) dumpTree(tree *PaneTree) PanelState {
	if tree == nil || tree.Root == nil {
		return dumpPanelState(&PaneNode{Kind: PaneSplit, Axis: Horizontal}, d.dumpPanel)
	}
	clone := ClonePaneTree(tree)
	clone.AdoptSizes(d.measured)
	// A persisted zero is the absent-slot sentinel and would read back as a
	// flex slot; the schema stores a concrete pixel size instead.
	walkPane(clone.Root, func(n *PaneNode) {
		if n.Kind != PaneSplit {
			return
		}
		for i, size := range n.Sizes {
			if size <= 0 {
				n.Sizes[i] = PanelMinSize
			}
		}
	})
	return dumpPanelState(clone.Root, d.dumpPanel)
}

func (d *DockArea) dumpPanel(id PanelID) PanelState {
	p := d.panels[id]
	if p == nil {
		return NewPanelState("")
	}
	payload, _ := json.Marshal(map[string]uint64{"id": uint64(id)})
	return PanelState{PanelName: p.name(), Children: []PanelState{}, Info: LeafInfo(payload)}
}

// Load replaces the area's layout with a persisted state. Panels are matched
// by id, then by name; unknown panels become registered placeholders so the
// layout survives a round trip.
func (d *DockArea) Load(state DockAreaState) error {
	d.version = 0
	d.hasVersion = false
	if state.Version != nil {
		d.version = *state.Version
		d.hasVersion = true
	}
	d.center = buildPanelTree(state.Center, RootKindSplit, d.loadPanel)
	d.docks = map[string]*dockRegion{}
	for _, ds := range []*DockState{state.LeftDock, state.RightDock, state.BottomDock} {
		if ds == nil {
			continue
		}
		r := newDockRegion(ds.Placement)
		r.tree = buildPanelTree(ds.Panel, RootKindAny, d.loadPanel)
		r.size = ds.Size
		if r.size <= 0 {
			r.size = PanelMinSize
		}
		r.open = ds.Open
		d.docks[ds.Placement] = r
	}
	d.displayed = map[NodeID]PanelID{}
	d.panelActive = map[PanelID]bool{}
	d.zoomNode = 0
	d.zoomPlacement = ""
	return nil
}

func (d *DockArea) loadPanel(state PanelState, info PanelInfo) PanelID {
	var payload struct {
		ID uint64 `json:"id"`
	}
	if len(info.Payload) > 0 {
		_ = json.Unmarshal(info.Payload, &payload)
	}
	if payload.ID != 0 {
		id := PanelID(payload.ID)
		if p := d.panels[id]; p != nil && (state.PanelName == "" || p.name() == state.PanelName) {
			return id
		}
	}
	for _, id := range d.panelOrder {
		if p := d.panels[id]; p != nil && p.name() == state.PanelName {
			return id
		}
	}
	name := state.PanelName
	if name == "" {
		name = "Panel"
	}
	return d.RegisterPanel(&DockPanel{
		Name:  name,
		Title: name,
		Content: func(*gpui.Window) gpui.Element {
			return elements.NewDiv().Size_Full().Flex().ItemsCenter().JustifyCenter().
				Child(elements.NewText(name + " is unavailable"))
		},
	})
}

// treeContaining returns the tree holding a panel.
func (d *DockArea) treeContaining(panel PanelID) *PaneTree {
	if d.center.ContainsPanel(panel) {
		return d.center
	}
	for _, placement := range []string{DockLeft, DockBottom, DockRight} {
		if r := d.docks[placement]; r != nil && r.tree.ContainsPanel(panel) {
			return r.tree
		}
	}
	return nil
}

// treeWithNode returns the tree containing a container id.
func (d *DockArea) treeWithNode(node NodeID) *PaneTree {
	tree, _ := d.treeWithNodeAndPlacement(node)
	return tree
}

func (d *DockArea) treeWithNodeAndPlacement(node NodeID) (*PaneTree, string) {
	if d.center.FindNode(node) != nil {
		return d.center, DockCenter
	}
	for _, placement := range []string{DockLeft, DockBottom, DockRight} {
		if r := d.docks[placement]; r != nil && r.tree.FindNode(node) != nil {
			return r.tree, placement
		}
	}
	return nil, ""
}

// region returns the runtime dock for a placement.
func (d *DockArea) region(placement string) *dockRegion { return d.docks[placement] }

// isLocked reports whether a group's tabs may not be rearranged.
func (d *DockArea) isLocked(placement string) bool {
	if placement == DockCenter {
		return false
	}
	r := d.docks[placement]
	return r != nil && r.locked
}

// isCollapsed reports whether a dock renders only its tab strip.
func (d *DockArea) isCollapsed(placement string) bool {
	if placement == DockCenter {
		return false
	}
	r := d.docks[placement]
	return r != nil && !r.open
}

// isVisible reports whether a panel is displayed in the tab list.
func (d *DockArea) isVisible(id PanelID) bool {
	p := d.panels[id]
	return p != nil && !p.Hidden
}

// panelClosable reports whether a panel wants a close affordance.
func (d *DockArea) panelClosable(id PanelID) bool {
	p := d.panels[id]
	return p != nil && p.Closable
}

// groupAlone reports whether a group is the only child of its parent split or
// the root of its tree, the condition the tab constraints call `is_alone`.
func (d *DockArea) groupAlone(node NodeID) bool {
	var alone bool
	var found bool
	d.eachTree(func(tree *PaneTree, _ string) {
		if found || tree.Root == nil {
			return
		}
		n := tree.FindNode(node)
		if n == nil {
			return
		}
		found = true
		parent, _ := findParent(tree.Root, n)
		alone = parent == nil || len(parent.Children) == 1
	})
	return alone
}

// groupDraggable reports whether the group may be rearranged: an unlocked
// group that is not alone with at most one visible panel.
func (d *DockArea) groupDraggable(node *PaneNode, placement string) bool {
	if node == nil || d.isLocked(placement) {
		return false
	}
	if d.groupAlone(node.ID) && len(d.visiblePanels(node)) <= 1 {
		return false
	}
	return true
}

// displayedPanel resolves the panel a group shows: the active tab when it is
// visible, otherwise the first visible tab.
func (d *DockArea) displayedPanel(n *PaneNode) PanelID {
	if n == nil || n.Kind != PaneTabs {
		return 0
	}
	if n.ActiveIx >= 0 && n.ActiveIx < len(n.Panels) {
		if id := n.Panels[n.ActiveIx]; d.isVisible(id) {
			return id
		}
	}
	for _, id := range n.Panels {
		if d.isVisible(id) {
			return id
		}
	}
	return 0
}

// visiblePanels returns the indices of visible panels in a group.
func (d *DockArea) visiblePanels(n *PaneNode) []int {
	var out []int
	for i, id := range n.Panels {
		if d.isVisible(id) {
			out = append(out, i)
		}
	}
	return out
}

// syncActive reconciles the active notification state with the trees. It
// deactivates before activating, never deactivates a panel that was never
// active, and keeps a panel active when it merely moves between groups.
func (d *DockArea) syncActive(w *gpui.Window) {
	live := map[NodeID]PanelID{}
	seen := map[PanelID]bool{}
	displayed := map[PanelID]bool{}
	collapsed := map[string]bool{}
	for _, placement := range []string{DockLeft, DockBottom, DockRight} {
		if r := d.docks[placement]; r != nil {
			collapsed[placement] = !r.open
		}
	}
	d.eachTree(func(tree *PaneTree, placement string) {
		walkPane(tree.Root, func(n *PaneNode) {
			if n.Kind != PaneTabs {
				return
			}
			panel := PanelID(0)
			if !collapsed[placement] {
				panel = d.displayedPanel(n)
			}
			live[n.ID] = panel
			if panel != 0 {
				displayed[panel] = true
			}
			for _, id := range n.Panels {
				seen[id] = true
			}
		})
	})
	// Forget panels removed from every tree without deactivating them.
	for id := range d.panelActive {
		if !seen[id] {
			delete(d.panelActive, id)
		}
	}
	// Deactivate first so a swap in one frame reports the old panel before
	// the new one; a panel that is still displayed somewhere stays active.
	for _, panel := range d.displayed {
		if panel == 0 || displayed[panel] || !d.panelActive[panel] {
			continue
		}
		if p := d.panels[panel]; p != nil && p.OnDeactivate != nil {
			p.OnDeactivate(w)
		}
		d.panelActive[panel] = false
	}
	for node, panel := range live {
		if panel != 0 && !d.panelActive[panel] {
			d.panelActive[panel] = true
			if p := d.panels[panel]; p != nil && p.OnActivate != nil {
				p.OnActivate(w)
			}
		}
		d.displayed[node] = panel
	}
	for node := range d.displayed {
		if _, ok := live[node]; !ok {
			delete(d.displayed, node)
		}
	}
}

// eachTree visits the center and every existing dock's tree.
func (d *DockArea) eachTree(visit func(*PaneTree, string)) {
	if d.center != nil {
		visit(d.center, DockCenter)
	}
	for _, placement := range []string{DockLeft, DockBottom, DockRight} {
		if r := d.docks[placement]; r != nil && r.tree != nil {
			visit(r.tree, placement)
		}
	}
}

// changed fires the layout callback and refreshes the window.
func (d *DockArea) changed(w *gpui.Window) {
	if w == nil {
		return
	}
	if d.onLayoutChanged != nil {
		d.onLayoutChanged(w)
	}
	w.Refresh()
}

// clearZoomIfMissing ends zoom when its group left the layout.
func (d *DockArea) clearZoomIfMissing() {
	if d.zoomNode == 0 {
		return
	}
	if d.treeWithNode(d.zoomNode) == nil {
		d.zoomNode = 0
		d.zoomPlacement = ""
	}
}

// adoptAllSizes copies measured child sizes into every split.
func (d *DockArea) adoptAllSizes() {
	d.eachTree(func(tree *PaneTree, _ string) {
		tree.AdoptSizes(d.measured)
	})
}

// String makes a dock drag payload readable in logs.
func (d *DockArea) String() string {
	return fmt.Sprintf("DockArea(panels=%d, docks=%d)", len(d.panels), len(d.docks))
}
