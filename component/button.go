package component

import (
	"github.com/FlameInTheDark/go-gpui-kit/icons"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// ButtonVariant enumerates the visual variants of Button (the kit
// ButtonVariant).
type ButtonVariant int

// Button variants.
const (
	// ButtonDefault is the default neutral button: page-tinted fill, input
	// border and foreground text (the kit ButtonVariant.Default).
	ButtonDefault ButtonVariant = iota
	// ButtonPrimary is the filled accent button.
	ButtonPrimary
	// ButtonSecondary is the neutral filled button.
	ButtonSecondary
	// ButtonDanger is the soft destructive button (tinted fill, danger text).
	ButtonDanger
	// ButtonOutline is a neutral button with a visible border.
	ButtonOutline
	// ButtonGhost is a transparent button revealed on hover.
	ButtonGhost
	// ButtonLink renders as a colored underlined link with no padding.
	ButtonLink
	// ButtonText renders as plain colored text with no padding.
	ButtonText
	// ButtonInfo is the soft informational button.
	ButtonInfo
	// ButtonSuccess is the soft positive/success button.
	ButtonSuccess
	// ButtonWarning is the soft warning button.
	ButtonWarning
)

// Button is a themed push button (the kit Button).
type Button struct {
	label     string
	variant   ButtonVariant
	size      Size
	children  []gpui.Element
	icon      string
	iconRight string
	onClick   func(ev gpui.ClickEvent, w *gpui.Window)
	onPress   func(w *gpui.Window)
	selected  bool
	disabled  bool
	loading   bool
	tooltip   string
	// tooltipPlacement switches the tooltip to the kit Tooltip component
	// (side placement with flip-to-fit) instead of the framework's plain
	// text tooltip; tip holds its persistent state across frames.
	tooltipPlacement string
	tooltipDelayMS   int64
	tooltipDelaySet  bool
	tip              *Tooltip
	elemID           gpui.ElementId
	compact          bool
	bold             bool
	outline          bool
	textColor        gc.Hsla
	hasText          bool
	bgColor          gc.Hsla
	hasBg            bool
	border           bool
	focus            gpui.FocusHandle

	// dropdownMenu is the DropdownMenu this button triggers (chained by
	// NewDropdownMenu so the toggle survives the innermost-clickable
	// dispatch rule); nil when the button is not a dropdown trigger.
	dropdownMenu *DropdownMenu

	// Group membership overrides, applied by ButtonGroup before layout.
	groupFirst    bool
	groupLast     bool
	groupVertical bool

	root *elements.Div
}

// NewButton creates a Button with the given label (default variant
// ButtonDefault, size SizeMd).
func NewButton(label string) *Button {
	return &Button{
		label:   label,
		variant: ButtonDefault,
		size:    SizeMd,
		focus:   gpui.NewFocusHandle(),
	}
}

// Variant switches the visual variant.
func (b *Button) Variant(v ButtonVariant) *Button { b.variant = v; return b }

// Size switches the size step.
func (b *Button) Size(s Size) *Button { b.size = s; return b }

// Label replaces the label text (an empty label turns the button into an
// icon-only button).
func (b *Button) Label(label string) *Button { b.label = label; return b }

// Child prepends arbitrary content (e.g. an icon element) before the
// built-in icon and label.
func (b *Button) Child(e gpui.Element) *Button {
	if e != nil {
		b.children = append(b.children, e)
	}
	return b
}

// Icon sets a leading lucide icon by name.
func (b *Button) Icon(name string) *Button { b.icon = name; return b }

// IconRight sets a trailing lucide icon by name.
func (b *Button) IconRight(name string) *Button { b.iconRight = name; return b }

// OnClick registers the click handler.
func (b *Button) OnClick(f func(ev gpui.ClickEvent, w *gpui.Window)) *Button {
	b.onClick = f
	return b
}

// OnPress registers the action-style handler; it fires on click too.
func (b *Button) OnPress(f func(w *gpui.Window)) *Button { b.onPress = f; return b }

// Selected marks the button as pressed/active (drawn with the primary fill
// regardless of variant).
func (b *Button) Selected(v bool) *Button { b.selected = v; return b }

// Disabled reports whether the button ignores interaction.
func (b *Button) Disabled() bool { return b.disabled }

// SetDisabled enables or disables the button.
func (b *Button) SetDisabled(v bool) { b.disabled = v }

// Loading shows a pulsing loader icon and swallows clicks while set.
func (b *Button) Loading(v bool) *Button { b.loading = v; return b }

// Tooltip attaches a tooltip text to the button.
func (b *Button) Tooltip(text string) *Button { b.tooltip = text; return b }

// TooltipPlacement sets the side the tooltip appears on ("bottom"
// default, "top", "left", "right"), flipping to the opposite side when
// the preferred side does not fit in the window. Setting a placement
// routes the tooltip through the kit Tooltip component.
func (b *Button) TooltipPlacement(s string) *Button { b.tooltipPlacement = s; return b }

// TooltipShowDelay sets the hover delay before the tooltip appears
// (default 500ms on the kit-Tooltip path, the framework default otherwise).
func (b *Button) TooltipShowDelay(ms int64) *Button {
	b.tooltipDelayMS = ms
	b.tooltipDelaySet = true
	return b
}

// ID sets the root element id.
func (b *Button) ID(id gpui.ElementId) *Button { b.elemID = id; return b }

// Compact reduces the horizontal padding.
func (b *Button) Compact() *Button { b.compact = true; return b }

// Bold renders the label with a bold weight.
func (b *Button) Bold() *Button { b.bold = true; return b }

// Outline switches the button to the outlined treatment of its variant: a
// tinted transparent fill, a variant-colored border and variant-colored text
// (the kit Button.outline). It composes with any variant.
func (b *Button) Outline() *Button { b.outline = true; return b }

// TextColor overrides the label and icon color.
func (b *Button) TextColor(c gc.Hsla) *Button { b.textColor = c; b.hasText = true; return b }

// BgColor overrides the background fill.
func (b *Button) BgColor(c gc.Hsla) *Button { b.bgColor = c; b.hasBg = true; return b }

// Border draws a 1px themed border on any variant.
func (b *Button) Border(v bool) *Button { b.border = v; return b }

// setGroupCorners records the joined-corners layout for ButtonGroup.
func (b *Button) setGroupCorners(first, last, vertical bool) {
	b.groupFirst, b.groupLast, b.groupVertical = first, last, vertical
}

// ElementID implements gpui.Element.
func (b *Button) ElementID() gpui.ElementId {
	if b.root == nil {
		return gpui.ElementId{}
	}
	return b.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (b *Button) RequestLayout(w *gpui.Window) {
	if b.tooltipPlacement != "" && b.tooltip != "" && !b.disabled {
		d := b.build(w)
		if d == nil {
			return
		}
		if b.tip == nil {
			b.tip = NewTooltipText(d, b.tooltip)
			// Stable anchor id across per-frame Button recreations so
			// the tooltip's persisted hover state survives rebuilds.
			if b.elemID != (gpui.ElementId{}) {
				b.tip.anchorID = "button-" + b.elemID.String()
			} else {
				b.tip.anchorID = "button-" + b.label + "|" + b.tooltip + "|" + b.tooltipPlacement
			}
		}
		b.tip.trigger = d
		b.tip.text = b.tooltip
		b.tip.Placement(b.tooltipPlacement)
		if b.tooltipDelaySet {
			b.tip.OpenDelayMS(b.tooltipDelayMS)
		}
		b.tip.RequestLayout(w)
		b.root = b.tip.root
		return
	}
	b.root = b.build(w)
	if b.root == nil {
		return
	}
	w.RequestLayoutElement(b.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds; a direct root.Prepaint
// call would leave ElementBounds empty and the div would paint nothing.
func (b *Button) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if b.tip != nil && b.tooltipPlacement != "" && b.tooltip != "" && !b.disabled {
		b.tip.Prepaint(w, bounds)
		return
	}
	if b.root == nil {
		return
	}
	if node, ok := w.NodeOf(b.root); ok {
		w.PrepaintElement(b.root, node)
		return
	}
	prepaintRoot(b.root, w, bounds)
}

// Paint implements gpui.Element. The root div paints through its node so it
// resolves the bounds recorded during prepaint.
func (b *Button) Paint(w *gpui.Window) {
	if b.tip != nil && b.tooltipPlacement != "" && b.tooltip != "" && !b.disabled {
		b.tip.Paint(w)
		return
	}
	if b.root == nil {
		return
	}
	w.PaintElement(b.root)
}

// btnVariantColors resolves the theme tokens of a variant: background,
// foreground, hover and active fills, and the variant border (transparent
// when the variant draws no border). Mirrors the kit ButtonVariant's
// normal/hovered/active styles.
func btnVariantColors(w *gpui.Window, v ButtonVariant) (bg, fg, hover, active, border gc.Hsla, bordered bool) {
	t := themed(w)
	switch v {
	case ButtonPrimary:
		return t.ButtonPrimary, t.ButtonPrimaryForeground, t.ButtonPrimaryHover, t.ButtonPrimaryActive, t.PrimaryBackground, false
	case ButtonDanger:
		return t.ButtonDanger, t.ButtonDangerForeground, t.ButtonDangerHover, t.ButtonDangerActive, t.ButtonDanger, false
	case ButtonInfo:
		return t.ButtonInfo, t.ButtonInfoForeground, t.ButtonInfoHover, t.ButtonInfoActive, t.ButtonInfo, false
	case ButtonSuccess:
		return t.ButtonSuccess, t.ButtonSuccessForeground, t.ButtonSuccessHover, t.ButtonSuccessActive, t.ButtonSuccess, false
	case ButtonWarning:
		return t.ButtonWarning, t.ButtonWarningForeground, t.ButtonWarningHover, t.ButtonWarningActive, t.ButtonWarning, false
	case ButtonOutline:
		return t.ButtonBackground, t.ButtonForeground, t.ButtonHover, t.ButtonActive, t.InputBorder, true
	case ButtonGhost:
		return gc.TransparentBlack(), t.SecondaryForeground, t.AccentBackground, t.ButtonActive, gc.TransparentBlack(), false
	case ButtonLink:
		return gc.TransparentBlack(), t.Link, gc.TransparentBlack(), gc.TransparentBlack(), gc.TransparentBlack(), false
	case ButtonText:
		return gc.TransparentBlack(), t.Foreground.Opacity(0.9), gc.TransparentBlack(), gc.TransparentBlack(), gc.TransparentBlack(), false
	case ButtonSecondary:
		return t.ButtonSecondary, t.ButtonSecondaryForeground, t.ButtonSecondaryHover, t.ButtonSecondaryActive, t.Border, false
	default:
		return t.ButtonBackground, t.ButtonForeground, t.ButtonHover, t.ButtonActive, t.InputBorder, true
	}
}

// btnOutlineColors resolves the outlined treatment of a variant: a 10%
// variant tint, a variant-colored border and text, and stronger tints on
// hover/active (the kit ButtonVariant.outline_*).
func btnOutlineColors(w *gpui.Window, v ButtonVariant) (bg, fg, hover, active, border gc.Hsla, bordered bool) {
	t := themed(w)
	tint := func(c gc.Hsla) (gc.Hsla, gc.Hsla, gc.Hsla) {
		return c.Opacity(0.1), c.Opacity(0.2), c.Opacity(0.4)
	}
	switch v {
	case ButtonPrimary:
		bg, hover, active = tint(t.PrimaryBackground)
		return bg, t.PrimaryBackground, hover, active, t.PrimaryBackground, true
	case ButtonDanger:
		bg, hover, active = tint(t.DangerBackground)
		return bg, t.DangerBackground, hover, active, t.DangerBackground.Opacity(0.6), true
	case ButtonInfo:
		bg, hover, active = tint(t.InfoBackground)
		return bg, t.InfoBackground, hover, active, t.InfoBackground.Opacity(0.6), true
	case ButtonSuccess:
		bg, hover, active = tint(t.SuccessBackground)
		return bg, t.SuccessBackground, hover, active, t.SuccessBackground.Opacity(0.6), true
	case ButtonWarning:
		bg, hover, active = tint(t.WarningBackground)
		return bg, t.WarningBackground, hover, active, t.WarningBackground.Opacity(0.6), true
	case ButtonSecondary:
		bg, hover, active = tint(t.ButtonSecondary)
		return bg, t.SecondaryForeground, hover, active, t.Border, true
	case ButtonGhost, ButtonLink, ButtonText:
		return gc.TransparentBlack(), t.SecondaryForeground, gc.TransparentBlack(), gc.TransparentBlack(), gc.TransparentBlack(), false
	default:
		return t.ButtonBackground, t.ButtonForeground, t.ButtonHover, t.ButtonActive, t.InputBorder, true
	}
}

// btnSpinner builds the pulsing loader icon shown while a button loads. The
// style system has no transform support, so the loader pulses its opacity
// instead of rotating (an elements.Animation driving an opacity wrapper).
func btnSpinner(w *gpui.Window, size float32, c gc.Hsla, key string) gpui.Element {
	svg := iconOf(w, icons.IconLoaderCircle, size, c)
	holder := elements.NewDiv()
	holder.StyleRef().Flex()
	holder.Child(svg)
	anim := elements.NewAnimation(900).WithRepeat().WithAutoreverse().WithEasing(elements.EaseInOutQuad())
	id := idFor("btn-spinner", key)
	return elements.WithAnimation(id, anim, holder, func(child gpui.Element, t float32) gpui.Element {
		d := elements.NewDiv()
		d.StyleRef().Flex()
		d.StyleRef().SetOpacity(0.3 + 0.7*t)
		d.Child(child)
		return d
	})
}

func (b *Button) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	inGroup := b.groupFirst || b.groupLast
	bg, fg, hover, active, borderColor, bordered := btnVariantColors(w, b.variant)
	if b.outline {
		bg, fg, hover, active, borderColor, bordered = btnOutlineColors(w, b.variant)
	}
	if b.selected {
		bg, hover = active, active
		switch b.variant {
		case ButtonLink:
			fg = t.LinkActive
		case ButtonText:
			fg = t.Foreground.Opacity(0.7)
		}
	}
	if b.hasText {
		fg = b.textColor
	}
	if b.hasBg {
		bg = b.bgColor
	}

	d := elements.NewDiv()
	if b.elemID != (gpui.ElementId{}) {
		d.ID(b.elemID)
	}
	st := d.StyleRef()
	st.Flex()
	// A button hugs its label: never let a flex parent compress it below
	// content width, or the centered nowrap label paints over its neighbors
	// when a bar or toolbar narrows (overflow should clip, not overlap).
	st.SetFlexShrink0()
	st.ItemsCenter()
	st.JustifyCenter()
	gap := float32(8)
	if b.size == SizeXs || b.size == SizeSm {
		gap = 4
	}
	st.SetGap(def(gap))
	height := b.size.buttonHeight()
	st.H(px(height))
	st.TextColor(fg)
	st.TextSize(geometry.PixelsLength(geometry.Px(b.size.fontSize())))
	st.WhitespaceNowrap()
	if b.bold {
		st.FontWeight(font.FontWeight(700))
	}
	if b.variant == ButtonLink {
		st.Underline()
	}

	radius := b.size.radius()
	switch {
	case inGroup && b.groupVertical:
		if b.groupFirst {
			st.RoundedTL(abs(radius))
			st.RoundedTR(abs(radius))
		} else if b.groupLast {
			st.RoundedBL(abs(radius))
			st.RoundedBR(abs(radius))
		} else {
			st.Rounded(abs(0))
		}
	case inGroup:
		if b.groupFirst {
			st.RoundedTL(abs(radius))
			st.RoundedBL(abs(radius))
		} else if b.groupLast {
			st.RoundedTR(abs(radius))
			st.RoundedBR(abs(radius))
		} else {
			st.Rounded(abs(0))
		}
	default:
		st.Rounded(abs(radius))
	}

	// Padding: link/text variants carry none; icon-only buttons are square;
	// compact halves it.
	iconOnly := b.label == "" && (b.icon != "" || b.iconRight != "") && len(b.children) == 0
	if iconOnly {
		st.W(px(height))
	} else if b.variant != ButtonLink && b.variant != ButtonText {
		pad := b.size.padding()
		if b.compact {
			pad *= 0.5
		}
		st.Px(def(pad))
		if b.compact {
			st.MinW(px(height))
		}
	}

	if bordered || b.border {
		if !bordered {
			borderColor = t.Border
		}
		st.SetBorderColor(borderColor)
		st.Border(abs(1))
	}
	st.BgColor(bg)

	if b.disabled || b.loading {
		st.CursorNotAllowed()
		if b.disabled {
			switch b.variant {
			case ButtonSecondary:
				st.BgColor(bg)
			case ButtonDefault, ButtonOutline:
				st.BgColor(bg.Opacity(0.5))
			case ButtonLink, ButtonGhost, ButtonText:
				st.BgColor(gc.TransparentBlack())
			default:
				st.BgColor(bg.Opacity(0.15))
			}
			st.TextColor(t.MutedForeground.Opacity(0.5))
		}
	} else {
		st.CursorPointer()
		d.TrackFocus(b.focus)
		d.FocusStyle(func(f *style.StyleRefinement) {
			f.Shadow([]style.BoxShadow{
				style.NewBoxShadow(0, 0, t.Ring).WithSpreadRadius(2),
			})
		})
		if b.variant == ButtonLink {
			d.Hover(func(h *style.StyleRefinement) { h.TextColor(t.LinkHover) })
			d.Active(func(a *style.StyleRefinement) { a.TextColor(t.LinkActive) })
		} else if b.variant == ButtonText {
			d.Hover(func(h *style.StyleRefinement) { h.TextColor(t.Foreground) })
			d.Active(func(a *style.StyleRefinement) { a.TextColor(t.Foreground.Opacity(0.7)) })
		} else if b.variant == ButtonGhost && !b.selected {
			d.Hover(func(h *style.StyleRefinement) {
				h.BgColor(hover)
				h.TextColor(t.AccentForeground)
			})
			d.Active(func(a *style.StyleRefinement) { a.BgColor(active) })
		} else if !b.selected {
			d.Hover(func(h *style.StyleRefinement) { h.BgColor(hover) })
			d.Active(func(a *style.StyleRefinement) { a.BgColor(active) })
		}
		if b.tooltip != "" && b.tooltipPlacement == "" {
			d.Tooltip(b.tooltip)
			if b.tooltipDelaySet {
				d.TooltipShowDelay(b.tooltipDelayMS)
			}
		}
		d.OnClick(func(ev gpui.ClickEvent, w *gpui.Window) {
			if b.disabled || b.loading {
				return
			}
			if b.onClick != nil {
				b.onClick(ev, w)
			}
			if b.onPress != nil {
				b.onPress(w)
			}
		})
	}

	if b.loading {
		// The implementation dims the whole button while loading and keeps the
		// spinner next to the content.
		op := float32(0.8)
		st.Opacity = &op
	}

	if b.loading {
		// Key the loader animation by something stable across frames: the
		// button's element id when set, else its label. The pointer address
		// changes whenever the view rebuilds the component (the common case
		// in declarative render functions), which reset the animation state
		// every frame and left the loader frozen.
		key := b.label
		if b.elemID != (gpui.ElementId{}) {
			key = b.elemID.String()
		}
		d.Child(btnSpinner(w, b.size.iconSize(), fg, key))
	} else {
		for _, c := range b.children {
			d.Child(c)
		}
		if b.icon != "" {
			d.Child(iconOf(w, b.icon, b.size.iconSize(), fg))
		}
	}
	if b.label != "" {
		d.Child(elements.NewText(b.label))
	}
	if !b.loading && b.iconRight != "" {
		d.Child(iconOf(w, b.iconRight, b.size.iconSize(), fg))
	}
	return d
}
