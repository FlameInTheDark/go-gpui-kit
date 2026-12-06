package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// TreeNode is one node of the Tree (the kit tree item).
type TreeNode struct {
	// ID is the stable identity used for selection and callbacks.
	ID string
	// Label is the row caption.
	Label string
	// Icon is an optional lucide icon name rendered before the label.
	Icon string
	// Children are nested nodes, visible while the parent is expanded.
	Children []*TreeNode
	// Data carries arbitrary caller state alongside the node.
	Data any
	// Expanded reports whether the node's children are visible. The tree
	// mutates this field when the user clicks the node's row.
	Expanded bool
	// Disabled nodes are grayed out and cannot be selected or expanded.
	Disabled bool
}

// Tree renders a recursive tree view with expand/collapse chevrons and
// selectable rows (the kit tree). Visible rows are flattened from the roots
// on every frame, so mutating node state between frames updates the view.
type Tree struct {
	roots      []*TreeNode
	onChange   func(id string, w *gpui.Window)
	onExpand   func(id string, expanded bool, w *gpui.Window)
	selectedID string
	indent     float32
	iconSize   float32
	guides     bool
	root       *elements.Div
}

// NewTree creates a Tree from the given root nodes.
func NewTree(roots []*TreeNode) *Tree {
	return &Tree{roots: roots, indent: 16, iconSize: 16}
}

// OnChange registers the selection handler (row click).
func (t *Tree) OnChange(f func(id string, w *gpui.Window)) *Tree { t.onChange = f; return t }

// OnExpand registers the expand/collapse handler (row or chevron click).
func (t *Tree) OnExpand(f func(id string, expanded bool, w *gpui.Window)) *Tree {
	t.onExpand = f
	return t
}

// SelectedID selects the node with the given id.
func (t *Tree) SelectedID(id string) *Tree { t.selectedID = id; return t }

// Selected returns the id of the selected node ("" when nothing is selected).
func (t *Tree) Selected() string { return t.selectedID }

// Indent sets the per-level indent width (default 16).
func (t *Tree) Indent(v float32) *Tree {
	if v > 0 {
		t.indent = v
	}
	return t
}

// IconSize sets the node icon side length (default 16).
func (t *Tree) IconSize(v float32) *Tree {
	if v > 0 {
		t.iconSize = v
	}
	return t
}

// ShowGuides draws vertical guide lines in the indent gutters.
func (t *Tree) ShowGuides() *Tree { t.guides = true; return t }

// ElementID implements gpui.Element.
func (t *Tree) ElementID() gpui.ElementId {
	if t.root == nil {
		return gpui.ElementId{}
	}
	return t.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (t *Tree) RequestLayout(w *gpui.Window) { t.root = mountRoot(t.build(w), w) }

// Prepaint implements gpui.Element.
func (t *Tree) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(t.root, w, bounds)
}

// Paint implements gpui.Element.
func (t *Tree) Paint(w *gpui.Window) { t.root.Paint(w) }

// treeRow is one flattened, currently visible node.
type treeRow struct {
	node  *TreeNode
	depth int
}

// treeFlatten collects the visible nodes depth-first.
func treeFlatten(roots []*TreeNode) []treeRow {
	var out []treeRow
	var walk func(nodes []*TreeNode, depth int)
	walk = func(nodes []*TreeNode, depth int) {
		for _, n := range nodes {
			if n == nil {
				continue
			}
			out = append(out, treeRow{node: n, depth: depth})
			if n.Expanded && len(n.Children) > 0 {
				walk(n.Children, depth+1)
			}
		}
	}
	walk(roots, 0)
	return out
}

func (t *Tree) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("tree", nil))
	st := root.StyleRef()
	st.FlexCol()
	st.W_Full()
	st.TextColor(th.Foreground)

	rowH := t.iconSize + 10
	if rowH < 24 {
		rowH = 24
	}
	for _, r := range treeFlatten(t.roots) {
		root.Child(t.buildRow(r.node, r.depth, rowH, th))
	}
	return root
}

func (t *Tree) buildRow(node *TreeNode, depth int, rowH float32, th *theme.Theme) *elements.Div {
	selected := node.ID != "" && node.ID == t.selectedID
	row := elements.NewDiv()
	row.ID(idFor("tree-row", node.ID))
	st := row.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.H(px(rowH))
	st.W_Full()
	st.Pl(def(8))
	st.Pr(def(8))
	st.Rounded(abs(4))
	st.CursorPointer()
	st.TextColor(th.Foreground)

	fg := th.Foreground
	if selected {
		st.BgColor(th.ListActiveBackground)
	}
	if node.Disabled {
		fg = th.MutedForeground
		st.CursorNotAllowed()
	} else if !selected {
		row.Hover(func(hs *style.StyleRefinement) { hs.BgColor(th.ListHoverBackground) })
	}
	st.TextColor(fg)

	// Indent gutters (and optional guide lines) one per level.
	for i := 0; i < depth; i++ {
		cell := elements.NewDiv()
		cell.ID(idFor("tree-guide", node.ID+"-"+strconvInt(i)))
		cst := cell.StyleRef()
		cst.W(px(t.indent))
		cst.Relative()
		if t.guides {
			line := elements.NewDiv()
			lst := line.StyleRef()
			lst.Absolute()
			lst.Left(px(t.indent/2 - 0.5))
			lst.Top(px(0))
			lst.Bottom(px(0))
			lst.W(px(1))
			lst.BgColor(th.Border)
			cell.Child(line)
		}
		row.Child(cell)
	}

	if len(node.Children) > 0 {
		row.Child(t.buildChevron(node, th))
	} else {
		spacer := elements.NewDiv()
		spacer.StyleRef().W(px(16))
		row.Child(spacer)
	}

	if node.Icon != "" {
		iconName := node.Icon
		if iconName == "folder" && node.Expanded {
			iconName = "folder-open"
		}
		iconWrap := elements.NewDiv()
		iconWrap.StyleRef().Pr(def(6))
		iconWrap.Child(icons.Svg(icons.IconName(iconName), t.iconSize, fg))
		row.Child(iconWrap)
	}
	row.Child(navKitText(node.Label, fg, th.FontSizeSm, 0))

	if !node.Disabled && (node.ID != "" || len(node.Children) > 0) {
		row.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			t.activate(node, w)
		})
	}
	return row
}

// activate handles a full click anywhere on a row — label, icon, or
// chevron: the row becomes selected and, for nodes with children, its
// expansion toggles. This mirrors upstream TreeState::on_entry_click
// (select + toggle on a full click), so folders open from the whole row,
// not just from the small chevron hitbox.
func (t *Tree) activate(node *TreeNode, w *gpui.Window) {
	if node.ID != "" {
		t.selectedID = node.ID
	}
	if len(node.Children) > 0 {
		node.Expanded = !node.Expanded
		if t.onExpand != nil {
			t.onExpand(node.ID, node.Expanded, w)
		}
	}
	if node.ID != "" && t.onChange != nil {
		t.onChange(node.ID, w)
	}
	w.Refresh()
}

func (t *Tree) buildChevron(node *TreeNode, th *theme.Theme) *elements.Div {
	chev := elements.NewDiv()
	chev.ID(idFor("tree-chevron", node.ID))
	cst := chev.StyleRef()
	cst.Flex()
	cst.ItemsCenter()
	cst.JustifyCenter()
	chev.Size(px(16), px(16))
	cst.Rounded(abs(3))
	if !node.Disabled {
		cst.CursorPointer()
		chev.Hover(func(hs *style.StyleRefinement) { hs.BgColor(th.MutedBackground) })
		// Same full-click activation as the row; the framework stops
		// propagation at this nested click handler, so it toggles once.
		chev.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			t.activate(node, w)
			w.StopPropagation()
		})
	}
	name := icons.IconChevronRight
	if node.Expanded {
		name = icons.IconChevronDown
	}
	chev.Child(icons.Svg(name, 14, th.MutedForeground))
	return chev
}
