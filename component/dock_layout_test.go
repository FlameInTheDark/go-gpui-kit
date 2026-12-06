package component_test

import (
	"encoding/json"
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

func tabsIDs(n *kit.PaneNode) []kit.PanelID {
	if n == nil || n.Kind != kit.PaneTabs {
		return nil
	}
	return append([]kit.PanelID(nil), n.Panels...)
}

// TestDockInsertIntoTabs covers the append, explicit index and active-index
// rules from the layout algebra.
func TestDockInsertIntoTabs(t *testing.T) {
	a, b, c := kit.PanelID(1), kit.PanelID(2), kit.PanelID(3)
	tree := kit.NewPaneTree(kit.RootKindSplit)
	tree.Root = kit.NewTabsNode(a)
	group := tree.Root.ID

	if r := tree.InsertPanel(b, kit.TabsTarget(group, -1, true)); !r.Changed {
		t.Fatal("append reported no change")
	}
	tabs := tree.Root
	if len(tabs.Panels) != 2 || tabs.Panels[0] != a || tabs.Panels[1] != b || tabs.ActiveIx != 1 {
		t.Fatalf("append = %v active %d", tabs.Panels, tabs.ActiveIx)
	}

	// Inserting before the active tab without activating keeps the displayed
	// panel displayed by shifting the index.
	if r := tree.InsertPanel(c, kit.TabsTarget(group, 0, false)); !r.Changed {
		t.Fatal("index insert reported no change")
	}
	if tabs.ActiveIx != 2 || tabs.Panels[2] != b {
		t.Fatalf("active after background insert = %d, panels %v", tabs.ActiveIx, tabs.Panels)
	}

	// An out-of-range index clamps to the end.
	tree.InsertPanel(4, kit.TabsTarget(group, 99, false))
	if len(tabs.Panels) != 4 || tabs.Panels[3] != 4 {
		t.Fatalf("clamped append = %v", tabs.Panels)
	}
}

// TestDockSplitBesideRoot covers wrapping a tab root in a split and inheriting
// the root slot.
func TestDockSplitBesideRoot(t *testing.T) {
	a, b := kit.PanelID(10), kit.PanelID(11)
	tree := kit.NewPaneTree(kit.RootKindAny)
	tree.Root = kit.NewTabsNode(a)

	tree.Split(tree.Root.ID, b, kit.PlacementRight, 240)
	if tree.Root.Kind != kit.PaneSplit || tree.Root.Axis != kit.Horizontal {
		t.Fatalf("root = %+v, want horizontal split", tree.Root)
	}
	if len(tree.Root.Children) != 2 {
		t.Fatalf("children = %d, want 2", len(tree.Root.Children))
	}
	if tree.Root.Sizes[0] != 0 || tree.Root.Sizes[1] != 240 {
		t.Fatalf("sizes = %v, want [0 240]", tree.Root.Sizes)
	}
	if got := tabsIDs(tree.Root.Children[0]); len(got) != 1 || got[0] != a {
		t.Fatalf("first child = %v", got)
	}
	if got := tabsIDs(tree.Root.Children[1]); len(got) != 1 || got[0] != b {
		t.Fatalf("second child = %v", got)
	}
}

// TestDockSplitSplicesSameAxis checks that inserting beside a child of a
// matching split becomes a sibling and halves an unconstrained slot.
func TestDockSplitSplicesSameAxis(t *testing.T) {
	a, b, c := kit.PanelID(20), kit.PanelID(21), kit.PanelID(22)
	left := kit.NewTabsNode(a)
	right := kit.NewTabsNode(b)
	tree := kit.NewPaneTree(kit.RootKindAny)
	tree.Root = kit.NewSplitNode(kit.Vertical, []*kit.PaneNode{left, right}, []float32{0, 0})

	tree.Split(left.ID, c, kit.PlacementBottom, 0)
	if len(tree.Root.Children) != 3 {
		t.Fatalf("children = %d, want 3", len(tree.Root.Children))
	}
	if tree.Root.Children[0] != left || tree.Root.Children[2] != right {
		t.Fatalf("unexpected order after splice")
	}
	if tree.Root.Sizes[0] != 0 || tree.Root.Sizes[1] != 0 || tree.Root.Sizes[2] != 0 {
		t.Fatalf("halving an unconstrained slot = %v, want zeros", tree.Root.Sizes)
	}

	// A named size takes exactly that size and leaves the neighbour alone.
	a2, b2, c2 := kit.PanelID(23), kit.PanelID(24), kit.PanelID(25)
	left2 := kit.NewTabsNode(a2)
	right2 := kit.NewTabsNode(b2)
	tree2 := kit.NewPaneTree(kit.RootKindAny)
	tree2.Root = kit.NewSplitNode(kit.Horizontal, []*kit.PaneNode{left2, right2}, []float32{400, 0})
	tree2.Split(left2.ID, c2, kit.PlacementRight, 100)
	if tree2.Root.Sizes[0] != 400 || tree2.Root.Sizes[1] != 100 || tree2.Root.Sizes[2] != 0 {
		t.Fatalf("named size = %v, want [400 100 0]", tree2.Root.Sizes)
	}
}

// TestDockRemoveNormalizes checks last-panel removal and single-child split
// collapse.
func TestDockRemoveNormalizes(t *testing.T) {
	a, b := kit.PanelID(30), kit.PanelID(31)
	tabsA := kit.NewTabsNode(a)
	tabsB := kit.NewTabsNode(b)
	tree := kit.NewPaneTree(kit.RootKindAny)
	tree.Root = kit.NewSplitNode(kit.Horizontal, []*kit.PaneNode{tabsA, tabsB}, []float32{100, 200})

	tree.RemovePanel(a)
	if tree.Root.Kind != kit.PaneTabs {
		t.Fatalf("root kind after removal = %v, want tabs", tree.Root.Kind)
	}
	if got := tabsIDs(tree.Root); len(got) != 1 || got[0] != b {
		t.Fatalf("remaining = %v", got)
	}

	// The center's split root is pinned even when it becomes empty.
	center := kit.NewPaneTree(kit.RootKindSplit)
	c := kit.PanelID(32)
	center.Root = kit.NewSplitNode(kit.Horizontal, []*kit.PaneNode{kit.NewTabsNode(c)}, []float32{0})
	center.RemovePanel(c)
	if center.Root == nil || center.Root.Kind != kit.PaneSplit {
		t.Fatalf("center root after last removal = %+v, want empty split", center.Root)
	}
}

// TestDockMoveAcrossTrees keeps the panel id as it moves.
func TestDockMoveAcrossTrees(t *testing.T) {
	a, b := kit.PanelID(40), kit.PanelID(41)
	tree := kit.NewPaneTree(kit.RootKindAny)
	tree.Root = kit.NewSplitNode(kit.Horizontal,
		[]*kit.PaneNode{kit.NewTabsNode(a), kit.NewTabsNode(b)}, []float32{0, 0})
	target := tree.Root.Children[1].ID

	tree.MovePanel(a, kit.TabsTarget(target, -1, true))
	if tree.Root.Kind != kit.PaneTabs {
		t.Fatalf("root after move = %+v, want the surviving tab group", tree.Root)
	}
	second := tabsIDs(tree.Root)
	if len(second) != 2 || second[0] != b || second[1] != a || tree.Root.ActiveIx != 1 {
		t.Fatalf("moved group = %v active %d", second, tree.Root.ActiveIx)
	}
}

// TestDockSetSizes checks mismatch and equality no-ops plus a real change.
func TestDockSetSizes(t *testing.T) {
	a, b := kit.PanelID(50), kit.PanelID(51)
	tree := kit.NewPaneTree(kit.RootKindAny)
	tree.Root = kit.NewSplitNode(kit.Horizontal,
		[]*kit.PaneNode{kit.NewTabsNode(a), kit.NewTabsNode(b)}, []float32{10, 20})
	id := tree.Root.ID

	if r := tree.SetSizes(id, []float32{30}); r.Changed {
		t.Fatal("mismatched set_sizes changed the tree")
	}
	if r := tree.SetSizes(id, []float32{10, 20}); r.Changed {
		t.Fatal("equal set_sizes changed the tree")
	}
	if r := tree.SetSizes(id, []float32{40, 60}); !r.Changed {
		t.Fatal("set_sizes did not change")
	}
	if tree.Root.Sizes[0] != 40 || tree.Root.Sizes[1] != 60 {
		t.Fatalf("sizes = %v", tree.Root.Sizes)
	}
}

// TestDockNormalizeScalesNestedSlots checks the distribute-slot rule.
func TestDockNormalizeScalesNestedSlots(t *testing.T) {
	x, y := kit.PanelID(64), kit.PanelID(65)
	horizontalInner := kit.NewSplitNode(kit.Horizontal,
		[]*kit.PaneNode{kit.NewTabsNode(x), kit.NewTabsNode(y)}, []float32{100, 300})
	tree := kit.NewPaneTree(kit.RootKindAny)
	tree.Root = kit.NewSplitNode(kit.Horizontal, []*kit.PaneNode{horizontalInner}, []float32{200})
	tree.Normalize()
	if len(tree.Root.Children) != 2 {
		t.Fatalf("scaled children = %d, want 2", len(tree.Root.Children))
	}
	if tree.Root.Sizes[0] != 50 || tree.Root.Sizes[1] != 150 {
		t.Fatalf("scaled sizes = %v, want [50 150]", tree.Root.Sizes)
	}
}

// TestDockAreaPersistenceRoundTrip exercises registry matching, dock size and
// open state across Dump and Load.
func TestDockAreaPersistenceRoundTrip(t *testing.T) {
	area := kit.NewDockArea().Version(5)
	editor := area.RegisterPanel(&kit.DockPanel{Name: "Editor", Title: "Editor"})
	output := area.RegisterPanel(&kit.DockPanel{Name: "Output", Title: "Output"})
	list := area.RegisterPanel(&kit.DockPanel{Name: "List", Title: "List"})
	area.SetCenter(kit.VSplit().
		Child(kit.TabsLayout().Panel(editor), 0).
		Child(kit.TabsLayout().Panel(output), 200).
		Tree(kit.RootKindSplit))
	area.SetDock(kit.DockLeft, kit.VSplit().
		Child(kit.TabsLayout().Panel(list), 0).
		Tree(kit.RootKindAny), 300)
	area.ToggleDock(kit.DockLeft, nil)
	if area.IsDockOpen(kit.DockLeft) {
		t.Fatal("toggle did not close the left dock")
	}

	state := area.Dump()
	if state.Version == nil || *state.Version != 5 {
		t.Fatalf("version = %v", state.Version)
	}
	if state.LeftDock == nil || state.LeftDock.Placement != kit.DockLeft {
		t.Fatalf("left dock = %+v", state.LeftDock)
	}
	if state.LeftDock.Open {
		t.Fatal("closed dock dumped as open")
	}
	if state.Center.PanelName != "StackPanel" || len(state.Center.Children) != 2 {
		t.Fatalf("center state = %+v", state.Center)
	}
	if state.Center.Info.Kind != kit.PanelInfoStack || state.Center.Info.Axis != 1 {
		t.Fatalf("center split info = %+v", state.Center.Info)
	}

	second := kit.NewDockArea()
	second.RegisterPanel(&kit.DockPanel{Name: "Editor", Title: "Editor"})
	second.RegisterPanel(&kit.DockPanel{Name: "Output", Title: "Output"})
	second.RegisterPanel(&kit.DockPanel{Name: "List", Title: "List"})
	if err := second.Load(state); err != nil {
		t.Fatal(err)
	}
	if got := second.DockSize(kit.DockLeft); got != 300 {
		t.Fatalf("loaded dock size = %v, want 300", got)
	}
	if second.IsDockOpen(kit.DockLeft) {
		t.Fatal("loaded dock should stay closed")
	}
	if second.Center().FirstTabs() == nil {
		t.Fatal("loaded center has no tabs")
	}
}

// TestDockAreaRemoveDock checks that a dock's panels leave the registry and
// that OnPanelRemoved fires for each.
func TestDockAreaRemoveDock(t *testing.T) {
	area := kit.NewDockArea()
	kept := area.RegisterPanel(&kit.DockPanel{Name: "Kept", Title: "Kept"})
	gone := area.RegisterPanel(&kit.DockPanel{Name: "Gone", Title: "Gone"})
	area.SetCenter(kit.VSplit().Child(kit.TabsLayout().Panel(kept), 0).Tree(kit.RootKindSplit))
	area.SetDock(kit.DockRight, kit.VSplit().Child(kit.TabsLayout().Panel(gone), 0).Tree(kit.RootKindAny), 200)

	var removed []kit.PanelID
	area.OnPanelRemoved(func(panel kit.PanelID, _ *gpui.Window) { removed = append(removed, panel) })
	area.RemoveDock(kit.DockRight, nil)

	if area.DockTree(kit.DockRight) != nil {
		t.Fatal("right dock still exists")
	}
	if area.Panel(gone) != nil {
		t.Fatal("removed panel is still registered")
	}
	if area.Panel(kept) == nil {
		t.Fatal("center panel was removed")
	}
	if len(removed) != 1 || removed[0] != gone {
		t.Fatalf("OnPanelRemoved = %v, want [%v]", removed, gone)
	}
}

// TestDockAreaAddPanel checks creation of a missing dock and activation of the
// arriving tab.
func TestDockAreaAddPanel(t *testing.T) {
	area := kit.NewDockArea()
	a := area.RegisterPanel(&kit.DockPanel{Name: "A", Title: "A"})
	b := area.RegisterPanel(&kit.DockPanel{Name: "B", Title: "B"})
	area.SetCenter(kit.VSplit().Child(kit.TabsLayout().Panel(a), 0).Tree(kit.RootKindSplit))

	area.AddPanel(b, kit.DockCenter, nil)
	tabs := area.Center().FirstTabs()
	if tabs == nil || len(tabs.Panels) != 2 || tabs.Panels[1] != b || tabs.ActiveIx != 1 {
		t.Fatalf("center after add = %+v", tabs)
	}

	c := area.RegisterPanel(&kit.DockPanel{Name: "C", Title: "C"})
	area.AddPanel(c, kit.DockBottom, nil)
	if area.DockTree(kit.DockBottom) == nil {
		t.Fatal("bottom dock was not created")
	}
	if !area.IsDockOpen(kit.DockBottom) {
		t.Fatal("created dock is not open")
	}
	if area.DockSize(kit.DockBottom) < kit.PanelMinSize {
		t.Fatalf("created dock size = %v", area.DockSize(kit.DockBottom))
	}
}

// TestDockAreaToggleAndZoom checks dock collapse and group zoom state.
func TestDockAreaToggleAndZoom(t *testing.T) {
	area := kit.NewDockArea()
	a := area.RegisterPanel(&kit.DockPanel{Name: "A", Title: "A"})
	b := area.RegisterPanel(&kit.DockPanel{Name: "B", Title: "B"})
	area.SetCenter(kit.VSplit().Child(kit.TabsLayout().Panel(a).Panel(b), 0).Tree(kit.RootKindSplit))
	area.SetDock(kit.DockBottom, kit.VSplit().Child(kit.TabsLayout().Panel(b), 0).Tree(kit.RootKindAny), 200)
	group := area.Center().FirstTabs()
	if group == nil {
		t.Fatal("center has no tabs")
	}
	area.ToggleZoom(group.ID, nil)
	if area.ZoomedNode() != group.ID {
		t.Fatal("zoom did not start")
	}
	area.ToggleZoom(group.ID, nil)
	if area.ZoomedNode() != 0 {
		t.Fatal("zoom did not stop")
	}
	area.ToggleDock(kit.DockBottom, nil)
	if area.IsDockOpen(kit.DockBottom) {
		t.Fatal("toggle did not close the bottom dock")
	}
	area.ToggleDock(kit.DockBottom, nil)
	if !area.IsDockOpen(kit.DockBottom) {
		t.Fatal("toggle did not reopen the bottom dock")
	}
	if area.IsDockCollapsible(kit.DockCenter) {
		t.Fatal("the center is not collapsible")
	}
}

func TestDockStateRoundTrip(t *testing.T) {
	doc := `{
		"center": {"panel_name":"StackPanel","info":{"stack":{"sizes":[0],"axis":1}},
			"children":[{"panel_name":"TabPanel","info":{"tabs":{"active_index":3}},
			"children":[{"panel_name":"Editor","info":{"panel":{"id":7}}}]}]},
		"left_dock":{"placement":"left","size":360,"open":true,
			"panel":{"panel_name":"StackPanel","info":{"stack":{"sizes":[360],"axis":1}},
			"children":[{"panel_name":"TabPanel","info":{"tabs":{"active_index":0}},
			"children":[{"panel_name":"List","info":{"panel":{"id":8}}}]}]}}
	}`
	var state kit.DockAreaState
	if err := json.Unmarshal([]byte(doc), &state); err != nil {
		t.Fatal(err)
	}
	if state.LeftDock == nil || state.LeftDock.Size != 360 {
		t.Fatalf("left dock = %+v", state.LeftDock)
	}
	if state.Center.Info.Kind != kit.PanelInfoStack || state.Center.Info.Axis != 1 {
		t.Fatalf("center info = %+v", state.Center.Info)
	}
	if state.Center.Children[0].Info.Kind != kit.PanelInfoTabs {
		t.Fatalf("center child info = %+v", state.Center.Children[0].Info)
	}

	out, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	var again kit.DockAreaState
	if err := json.Unmarshal(out, &again); err != nil {
		t.Fatal(err)
	}
	if again.Center.Children[0].Info.ActiveIndex != 3 {
		t.Fatalf("active index did not round trip: %s", out)
	}
	if again.LeftDock == nil || again.LeftDock.Placement != "left" {
		t.Fatalf("left dock did not round trip: %s", out)
	}
}
