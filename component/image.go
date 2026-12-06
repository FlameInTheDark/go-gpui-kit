package component

import (
	"image"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Image displays an image.Image with an object fit (the kit image). The
// painting goes through a canvas: the source is cropped (cover) or let the
// sprite scaler stretch it (contain/fill/none) into the destination rect.
type Image struct {
	img       image.Image
	fit       string
	width     float32
	height    float32
	rounded   float32
	grayscale bool
	border    bool
	caption   string

	// cover-crop cache: the cropped source rebuilt only when the crop rect
	// changes (PaintImage keys on the buffer identity).
	cropped    image.Image
	cropKey    [4]int
	srcW, srcH int

	root *elements.Div
}

// NewImage creates an image element displaying img with the "contain" fit.
func NewImage(img image.Image) *Image {
	return &Image{img: img, fit: "contain"}
}

// Fit sets the object fit: "contain" (default), "cover", "fill" or "none".
func (i *Image) Fit(mode string) *Image {
	switch mode {
	case "contain", "cover", "fill", "none":
		i.fit = mode
	default:
		i.fit = "contain"
	}
	return i
}

// Width sets the element width in logical pixels; when only one dimension is
// set the other derives from the image aspect ratio.
func (i *Image) Width(v float32) *Image { i.width = v; return i }

// Height sets the element height in logical pixels.
func (i *Image) Height(v float32) *Image { i.height = v; return i }

// Rounded rounds the painted image corners in logical pixels.
func (i *Image) Rounded(v float32) *Image { i.rounded = v; return i }

// Grayscale paints the image desaturated (handled by the sprite renderer).
func (i *Image) Grayscale(v bool) *Image { i.grayscale = v; return i }

// Border draws a 1px themed border around the image.
func (i *Image) Border(v bool) *Image { i.border = v; return i }

// Caption adds a muted caption line below the image.
func (i *Image) Caption(s string) *Image { i.caption = s; return i }

// ElementID implements gpui.Element.
func (i *Image) ElementID() gpui.ElementId {
	if i.root == nil {
		return gpui.ElementId{}
	}
	return i.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (i *Image) RequestLayout(w *gpui.Window) { i.root = mountRoot(i.build(w), w) }

// Prepaint implements gpui.Element.
func (i *Image) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(i.root, w, bounds)
}

// Paint implements gpui.Element.
func (i *Image) Paint(w *gpui.Window) { i.root.Paint(w) }

// sourceSize returns the image's pixel dimensions (1x1 for a nil image).
func (i *Image) sourceSize() (float32, float32) {
	if i.img == nil {
		return 1, 1
	}
	b := i.img.Bounds()
	return float32(b.Dx()), float32(b.Dy())
}

// elementSize resolves the element box: explicit sizes, aspect-derived when
// one dimension is missing, or the natural image size.
func (i *Image) elementSize() (float32, float32) {
	iw, ih := i.sourceSize()
	if iw <= 0 {
		iw = 1
	}
	if ih <= 0 {
		ih = 1
	}
	w, h := i.width, i.height
	if i.fit == "none" {
		if w <= 0 {
			w = iw
		}
		if h <= 0 {
			h = ih
		}
		return w, h
	}
	switch {
	case w > 0 && h > 0:
		return w, h
	case w > 0:
		return w, w * ih / iw
	case h > 0:
		return h * iw / ih, h
	default:
		return iw, ih
	}
}

func (i *Image) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	bw, bh := i.elementSize()
	d := elements.NewDiv()
	d.ID(idFor("image", 0))
	st := d.StyleRef()
	st.FlexCol()
	st.W(px(bw))
	if i.caption != "" {
		st.SetGap(def(4))
	} else {
		st.H(px(bh))
	}
	canvas := elements.NewCanvas(nil, i.paint)
	cvst := canvas.StyleRef()
	cvst.W(px(bw))
	if i.caption != "" {
		cvst.H(px(bh))
	} else {
		cvst.H_Full()
	}
	cvst.OverflowHidden()
	if i.rounded > 0 {
		cvst.Rounded(abs(i.rounded))
	}
	if i.border {
		cvst.SetBorderColor(t.Border)
		cvst.Border(abs(1))
	}
	d.Child(canvas)
	if i.caption != "" {
		capDiv := labelText(i.caption, t.MutedForeground, t.FontSizeXs)
		capDiv.ID(idFor("image-caption", 0))
		capDiv.StyleRef().JustifyCenter()
		capDiv.StyleRef().W_Full()
		d.Child(capDiv)
	}
	return d
}

// paint computes the destination rect for the fit mode and paints the
// (possibly cropped) source through the sprite scaler.
func (i *Image) paint(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
	if i.img == nil {
		return
	}
	iw, ih := i.sourceSize()
	if iw <= 0 || ih <= 0 {
		return
	}
	bw := bounds.Size.Width.AsF32()
	bh := bounds.Size.Height.AsF32()
	if bw <= 0 || bh <= 0 {
		return
	}
	bx := bounds.Origin.X.AsF32()
	by := bounds.Origin.Y.AsF32()

	var dest geometry.Bounds[geometry.Pixels]
	src := i.img
	switch i.fit {
	case "cover":
		src = i.coverCrop(bw, bh)
		dest = bounds
	case "fill":
		dest = bounds
	case "none":
		dest = rectAt(bx+(bw-iw)/2, by+(bh-ih)/2, iw, ih)
	default: // contain
		scale := bw / iw
		if ih*scale > bh {
			scale = bh / ih
		}
		dw, dh := iw*scale, ih*scale
		dest = rectAt(bx+(bw-dw)/2, by+(bh-dh)/2, dw, dh)
	}
	radii := geometry.AllCorners(geometry.Px(0))
	if i.rounded > 0 {
		radii = geometry.AllCorners(geometry.Px(i.rounded))
	}
	w.PaintImage(dest, radii, src, i.grayscale)
}

// coverCrop returns the source cropped to the destination aspect ratio,
// cached until the crop rect changes. Sources that cannot produce subimages
// are copied into a fresh RGBA buffer.
func (i *Image) coverCrop(bw, bh float32) image.Image {
	iw, ih := i.sourceSize()
	scale := bw / iw
	if ih*scale < bh {
		scale = bh / ih
	}
	sw := bw / scale
	sh := bh / scale
	if sw > iw {
		sw = iw
	}
	if sh > ih {
		sh = ih
	}
	cw := int(sw + 0.5)
	ch := int(sh + 0.5)
	if cw < 1 {
		cw = 1
	}
	if ch < 1 {
		ch = 1
	}
	key := [4]int{int(bw + 0.5), int(bh + 0.5), cw, ch}
	if i.cropped != nil && i.cropKey == key {
		return i.cropped
	}
	b := i.img.Bounds()
	x0 := b.Min.X + (b.Dx()-cw)/2
	y0 := b.Min.Y + (b.Dy()-ch)/2
	r := image.Rect(x0, y0, x0+cw, y0+ch)
	if sub, ok := i.img.(interface {
		SubImage(r image.Rectangle) image.Image
	}); ok {
		i.cropped = sub.SubImage(r)
	} else {
		out := image.NewRGBA(image.Rect(0, 0, cw, ch))
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				out.Set(x, y, i.img.At(r.Min.X+x, r.Min.Y+y))
			}
		}
		i.cropped = out
	}
	i.cropKey = key
	return i.cropped
}
