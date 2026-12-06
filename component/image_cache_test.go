package component_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

func imageCachePixel(win ctrlWin, x, y int) [4]byte {
	img := win.hw.Image()
	row := int(img.Width)
	i := (y*row + x) * 4
	return [4]byte{img.Pixels[i], img.Pixels[i+1], img.Pixels[i+2], img.Pixels[i+3]}
}

// TestCtrlPaintImageCacheTracksContent is the regression guard for the color
// picker's stale color map. PaintImage keys atlas tiles by image identity; a
// regenerated buffer could reuse the same address as the previous one and hit
// the old tile, so the area map kept showing the previous hue. Small images
// are now content-addressed: mutating the same buffer between frames must
// repaint the new pixels.
func TestCtrlPaintImageCacheTracksContent(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 8, 8))
	fill := func(c color.RGBA) {
		for i := 0; i < len(src.Pix); i += 4 {
			src.Pix[i] = c.R
			src.Pix[i+1] = c.G
			src.Pix[i+2] = c.B
			src.Pix[i+3] = c.A
		}
	}
	fill(color.RGBA{R: 255, A: 255})

	win := ctrlOpenWindow(t, geometry.SizePixels(40, 40),
		func(_ *gpui.Window, _ *app.App) gpui.Element {
			canvas := elements.NewCanvas(nil, func(bounds geometry.Bounds[geometry.Pixels], w *gpui.Window) {
				w.PaintImage(bounds, geometry.AllCorners(geometry.Px(0)), src, false)
			})
			canvas.StyleRef().SetSizeUniform(geometry.LengthFromPixels(geometry.Px(40)))
			return elements.NewDiv().Size_Full().Child(canvas)
		})

	if got := imageCachePixel(win, 20, 20); got[0] < 200 || got[2] > 50 {
		t.Fatalf("first frame = %v, want red", got)
	}
	fill(color.RGBA{B: 255, A: 255})
	win.w.Draw()
	if got := imageCachePixel(win, 20, 20); got[2] < 200 || got[0] > 50 {
		t.Fatalf("after mutating the buffer = %v, want blue (stale atlas tile)", got)
	}
}
