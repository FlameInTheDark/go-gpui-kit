package component

import (
	"sync/atomic"
)

// NodeID identifies a container in a pane tree (a split or a tab group).
// Ids are allocated from a process-wide counter and are never reused, so a
// container keeps its identity across edits, normalization and persistence.
type NodeID uint64

// PanelID identifies a panel. A panel keeps its id when it moves between
// containers.
type PanelID uint64

// NodeID allocates a fresh container id.
func newDockNodeID() NodeID {
	return NodeID(dockIDCounter.Add(1))
}

// NewPanelID allocates a fresh panel id.
func NewPanelID() PanelID {
	return PanelID(dockIDCounter.Add(1))
}

var dockIDCounter atomic.Uint64

// PaneKind discriminates the two container kinds.
type PaneKind int

const (
	// PaneSplit lays its children out along Axis with resizable slots.
	PaneSplit PaneKind = iota
	// PaneTabs shows one of its panels at a time behind a tab bar.
	PaneTabs
)

// Axis is the direction a split lays its children out in.
type Axis int

const (
	// Horizontal places children side by side (a row).
	Horizontal Axis = iota
	// Vertical stacks children top to bottom (a column).
	Vertical
)

// Placement names the side of a container a new group is placed on.
type Placement int

const (
	// PlacementCenter merges into the destination tab group.
	PlacementCenter Placement = iota
	// PlacementLeft places a new group left of the destination.
	PlacementLeft
	// PlacementRight places a new group right of the destination.
	PlacementRight
	// PlacementTop places a new group above the destination.
	PlacementTop
	// PlacementBottom places a new group below the destination.
	PlacementBottom
)

// Axis returns the split axis a placement runs along.
func (p Placement) Axis() Axis {
	switch p {
	case PlacementLeft, PlacementRight:
		return Horizontal
	default:
		return Vertical
	}
}

// Before reports whether the new group lands before the destination along the
// placement's axis.
func (p Placement) Before() bool {
	return p == PlacementLeft || p == PlacementTop
}

// RootKind pins the root container kind.
//
// The center of a dock area must serialize as a split even when empty, which
// RootKindSplit guarantees. A dock's root is unconstrained and may collapse
// to a tab group.
type RootKind int

const (
	// RootKindSplit keeps a split root no matter what.
	RootKindSplit RootKind = iota
	// RootKindAny lets the root collapse like any other node.
	RootKindAny
)

// PaneNode is one container in a pane tree: a split or a tab group.
//
// A split uses Children and Sizes. A tab group uses Panels and ActiveIx.
// Every edit normalizes the tree, so these invariants hold between calls:
// a split has len(Sizes) == len(Children), a tab group has
// 0 <= ActiveIx < len(Panels) once it has panels, and containers are never
// empty except for a pinned split root.
type PaneNode struct {
	ID   NodeID
	Kind PaneKind
	Axis Axis

	// Split children and their optional slot sizes (0 = flex).
	Children []*PaneNode
	Sizes    []float32

	// Tab group panels in display order and the displayed index.
	Panels   []PanelID
	ActiveIx int
}

// NewTabsNode creates a tab group holding the given panels.
func NewTabsNode(panels ...PanelID) *PaneNode {
	return &PaneNode{ID: newDockNodeID(), Kind: PaneTabs, Panels: panels}
}

// NewSplitNode creates a split with the given children and sizes.
func NewSplitNode(axis Axis, children []*PaneNode, sizes []float32) *PaneNode {
	return &PaneNode{ID: newDockNodeID(), Kind: PaneSplit, Axis: axis, Children: children, Sizes: sizes}
}

// IsSplit reports whether the node is a split container.
func (n *PaneNode) IsSplit() bool { return n != nil && n.Kind == PaneSplit }

// IsTabs reports whether the node is a tab group.
func (n *PaneNode) IsTabs() bool { return n != nil && n.Kind == PaneTabs }

// PaneTree is one region's layout as pure data: the center or one dock.
type PaneTree struct {
	Root     *PaneNode
	RootKind RootKind
}

// NewPaneTree creates an empty tree whose root is a split.
func NewPaneTree(rootKind RootKind) *PaneTree {
	return &PaneTree{
		Root:     &PaneNode{ID: newDockNodeID(), Kind: PaneSplit, Axis: Horizontal},
		RootKind: rootKind,
	}
}

// Empty reports whether the tree has no panels.
func (t *PaneTree) Empty() bool {
	if t == nil || t.Root == nil {
		return true
	}
	return len(t.Panels()) == 0
}

// Panels returns every panel id in pre-order.
func (t *PaneTree) Panels() []PanelID {
	if t == nil || t.Root == nil {
		return nil
	}
	var out []PanelID
	walkPane(t.Root, func(n *PaneNode) {
		if n.Kind == PaneTabs {
			out = append(out, n.Panels...)
		}
	})
	return out
}

// NodeIDs returns every container id in pre-order.
func (t *PaneTree) NodeIDs() []NodeID {
	if t == nil || t.Root == nil {
		return nil
	}
	var out []NodeID
	walkPane(t.Root, func(n *PaneNode) { out = append(out, n.ID) })
	return out
}

// ContainsPanel reports whether the panel lives in this tree.
func (t *PaneTree) ContainsPanel(panel PanelID) bool {
	for _, p := range t.Panels() {
		if p == panel {
			return true
		}
	}
	return false
}

// FirstTabs returns the first tab group in pre-order, or nil.
func (t *PaneTree) FirstTabs() *PaneNode {
	if t == nil {
		return nil
	}
	var found *PaneNode
	walkPane(t.Root, func(n *PaneNode) {
		if found == nil && n.Kind == PaneTabs {
			found = n
		}
	})
	return found
}

// FindNode returns the container with the given id, or nil.
func (t *PaneTree) FindNode(id NodeID) *PaneNode {
	if t == nil {
		return nil
	}
	var found *PaneNode
	walkPane(t.Root, func(n *PaneNode) {
		if found == nil && n.ID == id {
			found = n
		}
	})
	return found
}

// FindPanelNode returns the tab group holding the panel, or nil.
func (t *PaneTree) FindPanelNode(panel PanelID) *PaneNode {
	if t == nil {
		return nil
	}
	var found *PaneNode
	walkPane(t.Root, func(n *PaneNode) {
		if found != nil || n.Kind != PaneTabs {
			return
		}
		for _, p := range n.Panels {
			if p == panel {
				found = n
				return
			}
		}
	})
	return found
}

// FindPanelIndex returns the index of the panel inside its tab group and the
// group itself.
func (t *PaneTree) FindPanelIndex(panel PanelID) (*PaneNode, int) {
	node := t.FindPanelNode(panel)
	if node == nil {
		return nil, -1
	}
	for i, p := range node.Panels {
		if p == panel {
			return node, i
		}
	}
	return nil, -1
}

// walkPane visits the tree in pre-order.
func walkPane(n *PaneNode, visit func(*PaneNode)) {
	if n == nil {
		return
	}
	visit(n)
	for _, c := range n.Children {
		walkPane(c, visit)
	}
}

// findParent locates the parent split of a child node and the child's index.
func findParent(root, target *PaneNode) (*PaneNode, int) {
	if root == nil || target == nil || root.Kind != PaneSplit {
		return nil, -1
	}
	for i, c := range root.Children {
		if c == target {
			return root, i
		}
		if p, ix := findParent(c, target); p != nil {
			return p, ix
		}
	}
	return nil, -1
}

// EditResult reports whether an edit changed the tree.
type EditResult struct {
	Changed bool
}

// TabsTarget builds an InsertTarget that merges into a tab group.
func TabsTarget(node NodeID, ix int, activate bool) InsertTarget {
	return InsertTarget{Tabs: true, Node: node, Index: ix, Activate: activate}
}

// SplitTarget builds an InsertTarget that creates a group beside a node.
func SplitTarget(node NodeID, placement Placement, size float32) InsertTarget {
	return InsertTarget{Tabs: false, Node: node, Placement: placement, Size: size}
}

// InsertTarget names where a panel lands.
//
// When Tabs is true the panel is inserted into the tab group Node at Index
// (-1 appends). Otherwise the panel is placed in a fresh tab group beside
// Node on Placement, sized Size (0 = flexible).
type InsertTarget struct {
	Tabs      bool
	Node      NodeID
	Index     int
	Placement Placement
	Size      float32
	Activate  bool
}

// InsertPanel inserts a panel at the target and normalizes.
func (t *PaneTree) InsertPanel(panel PanelID, target InsertTarget) EditResult {
	if t == nil {
		return EditResult{}
	}
	mutated := t.applyInsert(panel, target)
	collapsed := t.normalizeReporting()
	return EditResult{Changed: mutated || collapsed}
}

// RemovePanel removes a panel from its tab group and normalizes.
func (t *PaneTree) RemovePanel(panel PanelID) EditResult {
	if t == nil {
		return EditResult{}
	}
	mutated := t.detachPanel(panel)
	collapsed := t.normalizeReporting()
	return EditResult{Changed: mutated || collapsed}
}

// MovePanel removes a panel and inserts it at the target, preserving its id.
func (t *PaneTree) MovePanel(panel PanelID, target InsertTarget) EditResult {
	if t == nil {
		return EditResult{}
	}
	detached := t.detachPanel(panel)
	inserted := t.applyInsert(panel, target)
	collapsed := t.normalizeReporting()
	return EditResult{Changed: detached || inserted || collapsed}
}

// Split places a panel in a new group beside at.
func (t *PaneTree) Split(at NodeID, panel PanelID, placement Placement, size float32) EditResult {
	return t.InsertPanel(panel, SplitTarget(at, placement, size))
}

// SetActive selects the tab at ix in the given group, clamping the index.
func (t *PaneTree) SetActive(node NodeID, ix int) EditResult {
	if t == nil {
		return EditResult{}
	}
	n := t.FindNode(node)
	if n == nil || n.Kind != PaneTabs {
		return EditResult{}
	}
	if ix < 0 {
		ix = 0
	}
	if ix == n.ActiveIx {
		return EditResult{}
	}
	n.ActiveIx = ix
	collapsed := t.normalizeReporting()
	return EditResult{Changed: true || collapsed}
}

// SetActiveIndex sets the active tab of a group by index without normalizing
// first; out-of-range indexes are clamped by normalization.
func (t *PaneTree) SetSizes(node NodeID, sizes []float32) EditResult {
	if t == nil {
		return EditResult{}
	}
	n := t.FindNode(node)
	if n == nil || n.Kind != PaneSplit || len(sizes) != len(n.Children) {
		return EditResult{}
	}
	if equalFloat32s(n.Sizes, sizes) {
		return EditResult{}
	}
	n.Sizes = append([]float32(nil), sizes...)
	return EditResult{Changed: true}
}

// AdoptSizes replaces slot sizes with measured pixel sizes where measured is
// positive. A zero measurement leaves the existing slot alone.
func (t *PaneTree) AdoptSizes(measured map[NodeID][]float32) {
	if t == nil {
		return
	}
	walkPane(t.Root, func(n *PaneNode) {
		if n.Kind != PaneSplit {
			return
		}
		actual, ok := measured[n.ID]
		if !ok || len(actual) != len(n.Sizes) {
			return
		}
		for i := range n.Sizes {
			if actual[i] > 0 {
				n.Sizes[i] = actual[i]
			}
		}
	})
}

// applyInsert mutates without normalizing.
func (t *PaneTree) applyInsert(panel PanelID, target InsertTarget) bool {
	if t == nil {
		return false
	}
	if target.Tabs {
		node := t.FindNode(target.Node)
		if node == nil || node.Kind != PaneTabs {
			return false
		}
		ix := target.Index
		if ix < 0 || ix > len(node.Panels) {
			ix = len(node.Panels)
		}
		node.Panels = append(node.Panels, 0)
		copy(node.Panels[ix+1:], node.Panels[ix:])
		node.Panels[ix] = panel
		if target.Activate {
			node.ActiveIx = ix
		} else if ix <= node.ActiveIx && len(node.Panels) > 1 {
			node.ActiveIx++
		}
		return true
	}
	return t.insertBeside(target.Node, panel, target.Placement, target.Size)
}

// insertBeside places panel in a new group beside node.
func (t *PaneTree) insertBeside(nodeID NodeID, panel PanelID, placement Placement, size float32) bool {
	target := t.FindNode(nodeID)
	if target == nil {
		return false
	}
	group := NewTabsNode(panel)
	before := placement.Before()

	if parent, ix := findParent(t.Root, target); parent != nil && parent.Axis == placement.Axis() {
		share := size
		if share <= 0 {
			half := parent.Sizes[ix] / 2
			parent.Sizes[ix] = half
			share = half
		}
		at := ix
		if !before {
			at = ix + 1
		}
		parent.Children = append(parent.Children, nil)
		copy(parent.Children[at+1:], parent.Children[at:])
		parent.Children[at] = group
		parent.Sizes = append(parent.Sizes, 0)
		copy(parent.Sizes[at+1:], parent.Sizes[at:])
		parent.Sizes[at] = share
		return true
	}

	wrapper := &PaneNode{ID: newDockNodeID(), Kind: PaneSplit, Axis: placement.Axis()}
	if before {
		wrapper.Children = []*PaneNode{group, target}
		wrapper.Sizes = []float32{size, 0}
	} else {
		wrapper.Children = []*PaneNode{target, group}
		wrapper.Sizes = []float32{0, size}
	}
	if parent, ix := findParent(t.Root, target); parent != nil {
		parent.Children[ix] = wrapper
		return true
	}
	// The target is the root.
	t.Root = wrapper
	return true
}

// detachPanel removes a panel from its group without normalizing.
func (t *PaneTree) detachPanel(panel PanelID) bool {
	node, ix := t.FindPanelIndex(panel)
	if node == nil || ix < 0 {
		return false
	}
	node.Panels = append(node.Panels[:ix], node.Panels[ix+1:]...)
	if ix < node.ActiveIx {
		node.ActiveIx--
	}
	return true
}

// Normalize collapses the tree to canonical shape.
func (t *PaneTree) Normalize() {
	if t == nil {
		return
	}
	t.normalizeReporting()
}

// normalizeReporting runs passes to a fixpoint and reports whether anything
// changed.
func (t *PaneTree) normalizeReporting() bool {
	if t == nil || t.Root == nil {
		return false
	}
	const maxPasses = 64
	changed := true
	anyChange := false
	for passes := 0; changed && passes < maxPasses; passes++ {
		changed = false
		normalizePane(t.Root, &changed)
		collapseRoot(t, &changed)
		anyChange = anyChange || changed
	}
	return anyChange
}

// normalizePane applies one bottom-up pass over a node's children.
func normalizePane(node *PaneNode, changed *bool) {
	if node == nil {
		return
	}
	if node.Kind == PaneTabs {
		clamped := node.ActiveIx
		if clamped > len(node.Panels)-1 {
			clamped = len(node.Panels) - 1
		}
		if clamped < 0 {
			clamped = 0
		}
		if node.ActiveIx != clamped {
			node.ActiveIx = clamped
			*changed = true
		}
		return
	}

	for _, child := range node.Children {
		normalizePane(child, changed)
	}

	// Rule 1: drop empty children.
	for i := 0; i < len(node.Children); {
		if isPaneEmpty(node.Children[i]) {
			node.Children = append(node.Children[:i], node.Children[i+1:]...)
			node.Sizes = append(node.Sizes[:i], node.Sizes[i+1:]...)
			*changed = true
			continue
		}
		i++
	}

	// Rule 2: a single-child split child is replaced by its child, which
	// inherits the slot the split occupied.
	for i := 0; i < len(node.Children); i++ {
		child := node.Children[i]
		if child.Kind != PaneSplit || len(child.Children) != 1 {
			continue
		}
		node.Children[i] = child.Children[0]
		*changed = true
	}

	// Rule 3: splice same-axis nesting.
	for i := 0; i < len(node.Children); {
		child := node.Children[i]
		if child.Kind != PaneSplit || child.Axis != node.Axis {
			i++
			continue
		}
		slot := node.Sizes[i]
		innerSizes := distributeSlot(slot, child.Sizes)
		count := len(child.Children)
		spliced := append([]*PaneNode(nil), child.Children...)
		node.Children = append(node.Children[:i], append(spliced, node.Children[i+1:]...)...)
		node.Sizes = append(node.Sizes[:i], append(innerSizes, node.Sizes[i+1:]...)...)
		i += count
		*changed = true
	}

	// Keep the parallel slices the same length even when a caller wrote a
	// malformed node; normalization must never leave the tree unusable.
	if len(node.Sizes) != len(node.Children) {
		sizes := make([]float32, len(node.Children))
		copy(sizes, node.Sizes)
		node.Sizes = sizes
	}
}

// distributeSlot spreads an outer slot across the inner sizes that replace it.
func distributeSlot(slot float32, inner []float32) []float32 {
	out := append([]float32(nil), inner...)
	if slot <= 0 {
		return out
	}
	total := float32(0)
	for _, s := range inner {
		if s <= 0 {
			return out
		}
		total += s
	}
	if total <= 0 {
		return out
	}
	for i := range out {
		out[i] = out[i] * (slot / total)
	}
	return out
}

// isPaneEmpty reports whether a container holds nothing.
func isPaneEmpty(n *PaneNode) bool {
	if n == nil {
		return true
	}
	if n.Kind == PaneSplit {
		return len(n.Children) == 0
	}
	return len(n.Panels) == 0
}

// collapseRoot unwraps a single-child split root for RootKindAny.
func collapseRoot(t *PaneTree, changed *bool) {
	if t.RootKind != RootKindAny || t.Root == nil {
		return
	}
	for t.Root.Kind == PaneSplit && len(t.Root.Children) == 1 {
		t.Root = t.Root.Children[0]
		*changed = true
	}
}

// ClonePaneTree returns a deep copy of the tree.
func ClonePaneTree(t *PaneTree) *PaneTree {
	if t == nil {
		return nil
	}
	return &PaneTree{Root: clonePaneNode(t.Root), RootKind: t.RootKind}
}

func clonePaneNode(n *PaneNode) *PaneNode {
	if n == nil {
		return nil
	}
	out := &PaneNode{ID: n.ID, Kind: n.Kind, Axis: n.Axis, ActiveIx: n.ActiveIx}
	out.Panels = append([]PanelID(nil), n.Panels...)
	out.Sizes = append([]float32(nil), n.Sizes...)
	for _, c := range n.Children {
		out.Children = append(out.Children, clonePaneNode(c))
	}
	return out
}

func equalFloat32s(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// DockLayout is a small builder for pane trees, mirroring the chainable
// layout constructors of the original API.
type DockLayout struct {
	node *PaneNode
}

// TabsLayout starts a tab group builder.
func TabsLayout() *DockLayout { return &DockLayout{node: NewTabsNode()} }

// VSplit starts a vertical split builder.
func VSplit() *DockLayout {
	return &DockLayout{node: &PaneNode{ID: newDockNodeID(), Kind: PaneSplit, Axis: Vertical}}
}

// HSplit starts a horizontal split builder.
func HSplit() *DockLayout {
	return &DockLayout{node: &PaneNode{ID: newDockNodeID(), Kind: PaneSplit, Axis: Horizontal}}
}

// Panel appends panels to a tab group.
func (l *DockLayout) Panel(panels ...PanelID) *DockLayout {
	if l.node.Kind == PaneTabs {
		l.node.Panels = append(l.node.Panels, panels...)
	}
	return l
}

// Child appends a child to a split with an optional size.
func (l *DockLayout) Child(child *DockLayout, size float32) *DockLayout {
	if l.node.Kind != PaneSplit || child == nil {
		return l
	}
	l.node.Children = append(l.node.Children, child.node)
	l.node.Sizes = append(l.node.Sizes, size)
	return l
}

// Build returns the builder's node.
func (l *DockLayout) Build() *PaneNode { return l.node }

// Tree wraps the layout in a pane tree with the given root kind.
func (l *DockLayout) Tree(rootKind RootKind) *PaneTree {
	return &PaneTree{Root: l.node, RootKind: rootKind}
}
