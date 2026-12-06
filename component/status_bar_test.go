package component

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// TestStatusBarNarrowDoesNotOverlap checks that squeezing the window does
// not compress status-bar buttons into each other: left items keep their
// natural width (clipping past the bar edge) and the pinned right item
// stays fully inside the bar.
func TestStatusBarNarrowDoesNotOverlap(t *testing.T) {
	labels := []string{"Line Number", "Soft Wrap", "Show Whitespaces", "Indent Guides", "Cursor Surrounding"}
	var buttons []*Button
	for _, label := range labels {
		buttons = append(buttons, NewButton(label).Variant(ButtonGhost).Size(SizeXs))
	}
	right := NewButton("37:4 (101 byte)").Variant(ButtonGhost).Size(SizeXs)

	bar := NewStatusBar()
	for _, b := range buttons {
		bar.Left(b)
	}
	bar.Right(right)

	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return bar })

	if pw, ok := win.PlatformWindow().(interface {
		Resize(geometry.Size[geometry.Pixels])
	}); ok {
		pw.Resize(geometry.SizePixels(340, 200))
	}
	win.Draw()

	bounds := make([]geometry.Bounds[geometry.Pixels], len(buttons))
	for i, b := range buttons {
		bounds[i] = win.ElementBounds(b)
		if bounds[i].Size.Width.AsF32() <= 0 {
			t.Fatalf("button %q has no bounds", labels[i])
		}
	}
	for i := 1; i < len(bounds); i++ {
		prevRight := bounds[i-1].Origin.X.AsF32() + bounds[i-1].Size.Width.AsF32()
		if bounds[i].Origin.X.AsF32() < prevRight-0.5 {
			t.Fatalf("buttons %q and %q overlap: %q starts at %v before %q ends at %v",
				labels[i-1], labels[i], labels[i], bounds[i].Origin.X.AsF32(), labels[i-1], prevRight)
		}
	}

	rb := win.ElementBounds(right)
	rbRight := rb.Origin.X.AsF32() + rb.Size.Width.AsF32()
	if rb.Origin.X.AsF32() < 0 || rbRight > 341 {
		t.Fatalf("right status item outside the bar: x=%v right=%v", rb.Origin.X.AsF32(), rbRight)
	}
	if rb.Origin.X.AsF32() < bounds[0].Origin.X.AsF32() {
		t.Fatalf("right status item overlaps the first left button")
	}
}
