package component

import (
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// GroupBoxVariant selects the surface treatment of a GroupBox.
type GroupBoxVariant int

// Group box variants.
const (
	// GroupBoxNormal is a bare container with a muted title (default).
	GroupBoxNormal GroupBoxVariant = iota
	// GroupBoxFill paints the surface with the group-box token background.
	GroupBoxFill
	// GroupBoxOutline frames the surface with a 1px border.
	GroupBoxOutline
)

// GroupBox renders a titled container grouping related content
// (the kit group box).
type GroupBox struct {
	title       string
	content     gpui.Element
	description string
	footer      gpui.Element
	variant     GroupBoxVariant
	padding     float32
	paddingSet  bool
	border      bool
	borderSet   bool
	root        *elements.Div
}

// NewGroupBox creates a GroupBox with the given title (Normal variant).
func NewGroupBox(title string) *GroupBox {
	return &GroupBox{title: title, variant: GroupBoxNormal}
}

// Content sets the body element rendered inside the framed surface.
func (g *GroupBox) Content(e gpui.Element) *GroupBox { g.content = e; return g }

// Description sets a muted supporting line rendered under the title.
func (g *GroupBox) Description(s string) *GroupBox { g.description = s; return g }

// Footer sets supporting content rendered below the surface, like a
// description (the kit GroupBox.footer).
func (g *GroupBox) Footer(e gpui.Element) *GroupBox { g.footer = e; return g }

// Variant selects the surface treatment.
func (g *GroupBox) Variant(v GroupBoxVariant) *GroupBox { g.variant = v; return g }

// Normal selects the bare Normal variant (default).
func (g *GroupBox) Normal() *GroupBox { g.variant = GroupBoxNormal; return g }

// Fill paints the surface with the group-box background.
func (g *GroupBox) Fill() *GroupBox { g.variant = GroupBoxFill; return g }

// Outline frames the surface with a 1px border.
func (g *GroupBox) Outline() *GroupBox { g.variant = GroupBoxOutline; return g }

// Padding overrides the variant's inner padding (16 for Fill/Outline, 0 for
// Normal).
func (g *GroupBox) Padding(v float32) *GroupBox {
	if v >= 0 {
		g.padding = v
		g.paddingSet = true
	}
	return g
}

// Border overrides the variant's border (Normal/Fill have none, Outline has
// one).
func (g *GroupBox) Border(v bool) *GroupBox {
	g.border = v
	g.borderSet = true
	return g
}

// ElementID implements gpui.Element.
func (g *GroupBox) ElementID() gpui.ElementId {
	if g.root == nil {
		return gpui.ElementId{}
	}
	return g.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (g *GroupBox) RequestLayout(w *gpui.Window) { g.root = mountRoot(g.build(w), w) }

// Prepaint implements gpui.Element.
func (g *GroupBox) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(g.root, w, bounds)
}

// Paint implements gpui.Element.
func (g *GroupBox) Paint(w *gpui.Window) { g.root.Paint(w) }

func (g *GroupBox) build(w *gpui.Window) *elements.Div {
	th := themed(w)
	root := elements.NewDiv()
	root.ID(idFor("group-box", g.title))
	st := root.StyleRef()
	st.FlexCol()
	st.W_Full()

	padded := g.variant != GroupBoxNormal
	rootGap := float32(16)
	if padded {
		rootGap = 12
	}
	st.SetGap(def(rootGap))
	st.TextColor(th.GroupBoxForeground)

	if g.title != "" || g.description != "" {
		// The title and its supporting description form one
		// leading block with a 4px gap; the block then sits one root gap
		// (12px) above the surface.
		head := elements.NewDiv()
		hst := head.StyleRef()
		hst.FlexCol()
		hst.W_Full()
		hst.SetGap(def(4))
		if g.title != "" {
			title := elements.NewDiv()
			tst := title.StyleRef()
			tst.TextColor(th.MutedForeground)
			tst.LineHeight(geometry.RelativeDefinite(1.25))
			title.Child(elements.NewText(g.title))
			head.Child(title)
		}
		if g.description != "" {
			head.Child(navKitText(g.description, th.MutedForeground, th.FontSizeXs, 0))
		}
		root.Child(head)
	}

	if g.content != nil {
		surface := elements.NewDiv()
		surface.ID(idFor("group-box-frame", g.title))
		fst := surface.StyleRef()
		fst.FlexCol()
		fst.W_Full()
		fst.SetGap(def(16))
		fst.Rounded(abs(th.Radius))
		fst.TextColor(th.GroupBoxForeground)
		if g.variant == GroupBoxFill {
			fst.BgColor(th.GroupBoxBackground)
		}
		pad := float32(0)
		if padded {
			pad = 16
		}
		if g.paddingSet {
			pad = g.padding
		}
		if pad > 0 {
			fst.P(def(pad))
		}
		bordered := g.variant == GroupBoxOutline
		if g.borderSet {
			bordered = g.border
		}
		if bordered {
			fst.SetBorderColor(th.Border)
			fst.Border(abs(1))
		}
		surface.Child(g.content)
		root.Child(surface)

		if g.footer != nil {
			foot := elements.NewDiv()
			fs := foot.StyleRef()
			fs.Mt(px(8))
			fs.TextSize(geometry.PixelsLength(geometry.Px(th.FontSizeSm)))
			fs.TextColor(th.MutedForeground)
			foot.Child(g.footer)
			root.Child(foot)
		}
	}
	return root
}
