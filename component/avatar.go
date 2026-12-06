package component

import (
	"image"
	"math"
	"strings"
	"unicode"

	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Avatar is a circular user badge showing an image or, as a fallback, the
// deterministic-color initials of its label (the kit Avatar).
type Avatar struct {
	label       string
	img         image.Image
	size        float32
	ring        bool
	borderColor gc.Hsla
	hasBorder   bool
	overlap     float32
	root        *elements.Div
}

// NewAvatar creates an Avatar showing the initials of the given label
// (default side length 48, the Medium avatar).
func NewAvatar(label string) *Avatar {
	return &Avatar{label: label, size: 48}
}

// Image sets the avatar picture; when set it replaces the initials.
func (a *Avatar) Image(img image.Image) *Avatar { a.img = img; return a }

// Size sets the side length in logical pixels.
func (a *Avatar) Size(px float32) *Avatar { a.size = px; return a }

// Ring draws a 2px ring border around the circle.
func (a *Avatar) Ring(v bool) *Avatar { a.ring = v; return a }

// BorderColor overrides the border color.
func (a *Avatar) BorderColor(c gc.Hsla) *Avatar { a.borderColor = c; a.hasBorder = true; return a }

// setOverlap records a negative left margin used by AvatarGroup to make the
// circles overlap.
func (a *Avatar) setOverlap(px float32) { a.overlap = px }

// ElementID implements gpui.Element.
func (a *Avatar) ElementID() gpui.ElementId {
	if a.root == nil {
		return gpui.ElementId{}
	}
	return a.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (a *Avatar) RequestLayout(w *gpui.Window) {
	a.root = a.build(w)
	if a.root == nil {
		return
	}
	w.RequestLayoutElement(a.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds; a direct root.Prepaint
// call would leave ElementBounds empty and the div would paint nothing.
func (a *Avatar) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if a.root == nil {
		return
	}
	if node, ok := w.NodeOf(a.root); ok {
		w.PrepaintElement(a.root, node)
		return
	}
	prepaintRoot(a.root, w, bounds)
}

// Paint implements gpui.Element. The root div paints through its node so it
// resolves the bounds recorded during prepaint.
func (a *Avatar) Paint(w *gpui.Window) {
	if a.root == nil {
		return
	}
	w.PaintElement(a.root)
}

// avatarInitials extracts up to two uppercase initials from the label.
func avatarInitials(label string) string {
	var b strings.Builder
	for _, f := range strings.Fields(label) {
		r := []rune(f)
		if len(r) == 0 {
			continue
		}
		b.WriteRune(unicode.ToUpper(r[0]))
		if b.Len() >= 2 {
			break
		}
	}
	return b.String()
}

// avatarIdentity holds the name-derived fallback colors (the kit
// IdentityColor): 12 evenly spaced OkLCH hues at a fixed lightness/chroma so
// every hue has the same perceived weight and legible text.
type avatarIdentity struct {
	background gc.Hsla
	foreground gc.Hsla
	border     gc.Hsla
}

func avatarIdentityFor(label string, dark bool) avatarIdentity {
	var h uint64
	for _, r := range label {
		h = h*31 + uint64(r)
	}
	hue := float32(h%12) * 30
	if dark {
		return avatarIdentity{
			background: oklchToHsla(0.30, 0.05, hue),
			foreground: oklchToHsla(0.82, 0.11, hue),
			border:     oklchToHsla(0.36, 0.06, hue),
		}
	}
	return avatarIdentity{
		background: oklchToHsla(0.97, 0.032, hue),
		foreground: oklchToHsla(0.50, 0.145, hue),
		border:     oklchToHsla(0.89, 0.05, hue),
	}
}

// oklchToHsla converts an OkLCH color to HSLA (OkLab -> linear sRGB -> sRGB
// -> HSL). The conversion mirrors the CSS Color 4 matrices.
func oklchToHsla(l, c, hueDeg float32) gc.Hsla {
	rad := hueDeg * 3.141592653589793 / 180
	a := c * cosf(rad)
	b := c * sinf(rad)
	lp := l + 0.3963377774*a + 0.2158037573*b
	mp := l - 0.1055613458*a - 0.0638541728*b
	sp := l - 0.0894841775*a - 1.2914855480*b
	l3, m3, s3 := lp*lp*lp, mp*mp*mp, sp*sp*sp
	r := 4.0767416621*l3 - 3.3077115913*m3 + 0.2309699292*s3
	g := -1.2684380046*l3 + 2.6097574011*m3 - 0.3413193965*s3
	bl := -0.0041960863*l3 - 0.7034186147*m3 + 1.7076147010*s3
	toSRGB := func(v float32) float32 {
		if v <= 0.0031308 {
			return 12.92 * v
		}
		return 1.055*powf(v, 1.0/2.4) - 0.055
	}
	r, g, bl = clamp01F(toSRGB(r)), clamp01F(toSRGB(g)), clamp01F(toSRGB(bl))
	maxc := maxf(r, maxf(g, bl))
	minc := minf(r, minf(g, bl))
	light := (maxc + minc) / 2
	delta := maxc - minc
	sat := float32(0)
	if delta > 0 {
		if light > 0.5 {
			sat = delta / (2 - maxc - minc)
		} else {
			sat = delta / (maxc + minc)
		}
	}
	h := float32(0)
	if delta > 0 {
		switch maxc {
		case r:
			h = (g - bl) / delta
			if g < bl {
				h += 6
			}
		case g:
			h = (bl-r)/delta + 2
		default:
			h = (r-g)/delta + 4
		}
		h *= 60
	}
	return gc.HSLA(h/360, sat, light, 1)
}

func powf(v, e float32) float32 { return float32(math.Pow(float64(v), float64(e))) }
func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
func clamp01F(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (a *Avatar) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	radius := a.size / 2
	identity := avatarIdentityFor(a.label, t.IsDark())

	d := elements.NewDiv()
	d.ID(idFor("avatar", a.label))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()
	st.JustifyCenter()
	st.W(px(a.size))
	st.H(px(a.size))
	st.Rounded(abs(radius))
	st.OverflowHidden()
	if a.overlap != 0 {
		st.Ml(px(a.overlap))
	}
	if a.ring {
		st.SetBorderColor(t.Ring)
		st.Border(abs(2))
	} else {
		border := identity.border
		if a.hasBorder {
			border = a.borderColor
		}
		st.SetBorderColor(border)
		st.Border(abs(1))
	}

	if a.img != nil {
		cv := elements.NewCanvas(nil, func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
			w.PaintImage(bounds, geometry.AllCorners(geometry.Px(radius)), a.img, false)
		})
		cv.StyleRef().W(px(a.size))
		cv.StyleRef().H(px(a.size))
		d.Child(cv)
		return d
	}

	st.BgColor(identity.background)
	st.TextColor(identity.foreground)
	textSize := a.size * 0.5
	switch {
	case a.size <= 18:
		textSize = 10.4
	case a.size <= 26:
		textSize = t.FontSizeXs
	case a.size <= 56:
		textSize = t.FontSizeSm
	default:
		textSize = 30
		st.FontWeight(font.FontWeight(600))
	}
	st.TextSize(geometry.PixelsLength(geometry.Px(textSize)))
	d.Child(elements.NewText(avatarInitials(a.label)))
	return d
}

// AvatarGroup lays avatars out in an overlapping row with an optional "+N"
// overflow chip (the kit AvatarGroup).
type AvatarGroup struct {
	avatars      []*Avatar
	max          int
	showOverflow bool
	size         float32
	root         *elements.Div
}

// NewAvatarGroup creates a group from the given avatars. It
// shows at most three; extra avatars are hidden unless an overflow indicator
// is requested with Max/ShowOverflow.
func NewAvatarGroup(avatars ...*Avatar) *AvatarGroup {
	return &AvatarGroup{avatars: avatars, max: 3}
}

// Max limits how many avatars are shown (`limit`, default 3).
func (g *AvatarGroup) Max(n int) *AvatarGroup {
	g.max = n
	return g
}

// Ellipsis shows a trailing "⋯" avatar when the group has more entries than
// Max (`ellipsis`, default off).
func (g *AvatarGroup) Ellipsis() *AvatarGroup { g.showOverflow = true; return g }

// ShowOverflow controls the trailing overflow chip (default false).
func (g *AvatarGroup) ShowOverflow(v bool) *AvatarGroup { g.showOverflow = v; return g }

// Size applies a side length to every avatar (and the overflow chip).
func (g *AvatarGroup) Size(px float32) *AvatarGroup { g.size = px; return g }

// ElementID implements gpui.Element.
func (g *AvatarGroup) ElementID() gpui.ElementId {
	if g.root == nil {
		return gpui.ElementId{}
	}
	return g.root.ElementID()
}

// RequestLayout implements gpui.Element. The fresh tree is registered as a
// proper layout node (RequestLayoutElement) so the window records the node
// for both the wrapper and its root div.
func (g *AvatarGroup) RequestLayout(w *gpui.Window) {
	g.root = g.build(w)
	if g.root == nil {
		return
	}
	w.RequestLayoutElement(g.root)
}

// Prepaint implements gpui.Element. The root div is prepainted through its
// recorded node so the window records its bounds; a direct root.Prepaint
// call would leave ElementBounds empty and the div would paint nothing.
func (g *AvatarGroup) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	if g.root == nil {
		return
	}
	if node, ok := w.NodeOf(g.root); ok {
		w.PrepaintElement(g.root, node)
		return
	}
	prepaintRoot(g.root, w, bounds)
}

// Paint implements gpui.Element. The root div paints through its node so it
// resolves the bounds recorded during prepaint.
func (g *AvatarGroup) Paint(w *gpui.Window) {
	if g.root == nil {
		return
	}
	w.PaintElement(g.root)
}

func (g *AvatarGroup) build(w *gpui.Window) *elements.Div {
	t := themed(w)

	d := elements.NewDiv()
	d.ID(idFor("avatar-group", nil))
	st := d.StyleRef()
	st.Flex()
	st.ItemsCenter()

	shown := g.avatars
	overflow := 0
	if g.max > 0 && len(g.avatars) > g.max {
		shown = g.avatars[:g.max]
		overflow = len(g.avatars) - g.max
	}

	side := float32(48)
	if g.size > 0 {
		side = g.size
	}
	overlap := side * 0.3

	for i, a := range shown {
		if g.size > 0 {
			a.Size(g.size)
		}
		if i > 0 {
			a.setOverlap(-overlap)
		}
		d.Child(a)
	}
	if overflow > 0 && g.showOverflow {
		chip := elements.NewDiv()
		chip.ID(idFor("avatar-overflow", overflow))
		cst := chip.StyleRef()
		cst.Flex()
		cst.ItemsCenter()
		cst.JustifyCenter()
		cst.W(px(side))
		cst.H(px(side))
		cst.Rounded(abs(side / 2))
		cst.Ml(px(-overlap + 4))
		cst.BgColor(t.SecondaryBackground)
		cst.TextColor(t.MutedForeground)
		cst.TextSize(geometry.PixelsLength(geometry.Px(side * 0.4)))
		chip.Child(elements.NewText("⋯"))
		d.Child(chip)
	}
	return d
}
