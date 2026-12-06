package component

import (
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// BubbleVariant selects the visual treatment of a chat Bubble (the kit
// bubble, condensed to the conversation roles).
type BubbleVariant int

// Bubble variants.
const (
	// BubbleUser renders a filled primary surface aligned to the right.
	BubbleUser BubbleVariant = iota
	// BubbleAssistant renders a muted surface aligned to the left.
	BubbleAssistant
	// BubbleSystem renders centered muted small text without a surface.
	BubbleSystem
)

// defaultBubbleWidth is the MaxWidth applied when MaxWidth was never set.
const defaultBubbleWidth float32 = 480

// fontWeightSemibold is the author-name weight.
const fontWeightSemibold = 600

// Bubble renders a chat bubble (the kit bubble): the message text on a
// rounded surface with one corner kept tight on the sender side, an optional
// author/timestamp header, and role-dependent alignment and colors.
type Bubble struct {
	text       string
	variant    BubbleVariant
	author     string
	timestamp  string
	maxWidth   float32
	color      gc.Hsla
	hasColor   bool
	reactions  []string
	onReaction func(emoji string, w *gpui.Window)
	root       *elements.Div
}

// NewBubble creates a user bubble with the given text.
func NewBubble(text string) *Bubble {
	return &Bubble{text: text, variant: BubbleUser, maxWidth: defaultBubbleWidth}
}

// Variant switches the bubble role (default BubbleUser).
func (b *Bubble) Variant(v BubbleVariant) *Bubble { b.variant = v; return b }

// Author sets the sender name shown above the text.
func (b *Bubble) Author(a string) *Bubble { b.author = a; return b }

// Timestamp sets the timestamp shown next to the author name.
func (b *Bubble) Timestamp(ts string) *Bubble { b.timestamp = ts; return b }

// MaxWidth caps the bubble width in logical pixels (default 480; <= 0 keeps
// the default).
func (b *Bubble) MaxWidth(w float32) *Bubble {
	if w > 0 {
		b.maxWidth = w
	}
	return b
}

// Color overrides the bubble surface color (user/assistant variants) or the
// text color (system variant).
func (b *Bubble) Color(c gc.Hsla) *Bubble { b.color = c; b.hasColor = true; return b }

// Reactions sets reaction chips shown under the bubble. Each entry is an
// emoji optionally followed by a space and a count (e.g. "♥ 2").
func (b *Bubble) Reactions(r []string) *Bubble { b.reactions = r; return b }

// OnReaction registers the handler fired when a reaction chip is clicked.
func (b *Bubble) OnReaction(f func(emoji string, w *gpui.Window)) *Bubble {
	b.onReaction = f
	return b
}

// ElementID implements gpui.Element.
func (b *Bubble) ElementID() gpui.ElementId {
	if b.root == nil {
		return gpui.ElementId{}
	}
	return b.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (b *Bubble) RequestLayout(w *gpui.Window) { b.root = mountRoot(b.build(w), w) }

// Prepaint implements gpui.Element.
func (b *Bubble) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(b.root, w, bounds)
}

// Paint implements gpui.Element.
func (b *Bubble) Paint(w *gpui.Window) { b.root.Paint(w) }

func (b *Bubble) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	// Outer row owns the alignment; the bubble surface sizes to its content.
	row := elements.NewDiv()
	row.ID(idFor("bubble", nil))
	st := row.StyleRef()
	st.Flex()
	st.MinW_0()
	if b.variant == BubbleSystem {
		st.Flex1()
		st.JustifyCenter()
	} else if b.variant == BubbleUser {
		st.JustifyEnd()
	} else {
		st.JustifyStart()
	}

	surface := elements.NewDiv()
	surf := surface.StyleRef()
	surf.FlexCol()
	surf.MinW_0()
	surf.MaxW(px(b.maxWidth))
	surf.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	surf.LineHeight(def(20))

	isUser := b.variant == BubbleUser
	isSystem := b.variant == BubbleSystem

	// Surface colors: user fills primary, assistant fills muted, system has
	// no surface at all. Color overrides the surface (or text) color.
	if !isSystem {
		bg := t.MutedBackground
		fg := t.Foreground
		if isUser {
			bg = t.PrimaryBackground
			fg = t.PrimaryForeground
		}
		if b.hasColor {
			bg = b.color
		}
		surf.BgColor(bg)
		surf.TextColor(fg)
		surf.Px(def(12))
		surf.Py(def(8))
		surf.Rounded(abs(t.RadiusLg))
		// Tight corner on the sender side.
		if isUser {
			surf.RoundedBR(abs(4))
		} else {
			surf.RoundedBL(abs(4))
		}
	} else {
		fg := t.MutedForeground
		if b.hasColor {
			fg = b.color
		}
		surf.TextColor(fg)
		surf.Px(def(8))
		surf.Py(def(2))
	}

	// Meta color under the surface color: the timestamp sits below the name.
	metaColor := t.MutedForeground
	if isUser {
		metaColor = t.PrimaryForeground.Opacity(0.7)
	}

	if b.author != "" || b.timestamp != "" {
		head := elements.NewDiv()
		hs := head.StyleRef()
		hs.Flex()
		hs.ItemsBaseline()
		gap := float32(6)
		if isSystem {
			gap = 4
		}
		hs.SetGap(def(gap))
		if b.author != "" {
			name := elements.NewDiv()
			ns := name.StyleRef()
			// The name carries the semibold weight; the body stays regular.
			ns.FontWeight(font.FontWeight(fontWeightSemibold))
			head.Child(name.Child(elements.NewText(b.author)))
		}
		if b.timestamp != "" {
			time := elements.NewDiv()
			ts := time.StyleRef()
			ts.TextColor(metaColor)
			ts.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeXs)))
			head.Child(time.Child(elements.NewText(b.timestamp)))
		}
		surface.Child(head)
	}
	surface.Child(elements.NewText(b.text))
	col := elements.NewDiv()
	col.ID(idFor("bubble-col", b.text))
	colst := col.StyleRef()
	colst.FlexCol()
	colst.MinW(px(0))
	colst.SetGap(def(4))
	colst.MaxW(px(b.maxWidth))
	if b.variant == BubbleUser {
		colst.ItemsEnd()
	} else if b.variant == BubbleSystem {
		colst.ItemsCenter()
	} else {
		colst.ItemsStart()
	}
	col.Child(surface)

	if len(b.reactions) > 0 {
		reacts := elements.NewDiv()
		rs := reacts.StyleRef()
		rs.Flex()
		rs.ItemsCenter()
		reacts.FlexWrap()
		rs.SetGap(def(4))
		for _, r := range b.reactions {
			emoji, count := splitReaction(r)
			chip := elements.NewDiv()
			chip.ID(idFor("bubble-reaction", b.text+emoji))
			chs := chip.StyleRef()
			chs.Flex()
			chs.ItemsCenter()
			chs.SetGap(def(3))
			chs.BgColor(t.MutedBackground)
			chs.SetBorderColor(t.Border)
			chs.Border(abs(1))
			chs.Rounded(abs(t.RadiusLg))
			chs.Px(def(7))
			chs.Py(def(2))
			chs.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeXs)))
			chs.CursorPointer()
			chip.Hover(func(h *style.StyleRefinement) {
				h.BgColor(t.SecondaryBackground)
			})
			chip.Child(elements.NewText(emoji))
			if count != "" {
				cn := elements.NewDiv()
				cn.StyleRef().TextColor(t.MutedForeground)
				chip.Child(cn.Child(elements.NewText(count)))
			}
			hit := emoji
			if b.onReaction != nil {
				chip.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
					b.onReaction(hit, w)
				})
			}
			reacts.Child(chip)
		}
		col.Child(reacts)
	}

	row.Child(col)
	return row
}
