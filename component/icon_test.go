package component

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

func iconBounds(t *testing.T, win *gpui.Window, ic *Icon) geometry.Bounds[geometry.Pixels] {
	t.Helper()
	if ic.inner == nil {
		t.Fatal("icon inner not built")
	}
	// ElementBounds is keyed by the painted wrapper instance, so assert
	// the resolved Svg style size (set from Px/Size/theme fallback).
	st := ic.inner.StyleRef()
	if st.Size == nil || st.Size.Width == nil || st.Size.Height == nil {
		t.Fatal("icon Svg has no resolved size in its style")
	}
	wpx, _ := (*st.Size.Width).ToPixels(geometry.PixelsLength(geometry.PixelsZero), geometry.Px(16))
	hpx, _ := (*st.Size.Height).ToPixels(geometry.PixelsLength(geometry.PixelsZero), geometry.Px(16))
	return geometry.BoundsPixels(0, 0, wpx.AsF32(), hpx.AsF32())
}

func TestIconNamedSizes(t *testing.T) {
	xl := NewIcon(icons.IconCheck).Size(SizeLg)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return xl })
	b := iconBounds(t, win, xl)
	if b.Size.Width.AsF32() != 24 || b.Size.Height.AsF32() != 24 {
		t.Fatalf("SizeLg icon bounds = %v, want 24x24", b.Size)
	}

	px := NewIcon(icons.IconCheck).Px(30)
	win2 := openEditorWindow(t, func(*gpui.Window) gpui.Element { return px })
	b = iconBounds(t, win2, px)
	if b.Size.Width.AsF32() != 30 {
		t.Fatalf("Px(30) icon width = %v, want 30", b.Size.Width.AsF32())
	}

	// Explicit Px clears the enum step and vice versa.
	px.Size(SizeSm)
	if px.px != 0 || px.size == nil || *px.size != SizeSm {
		t.Fatalf("Size() after Px(): px=%v size=%v, want enum set, px cleared", px.px, px.size)
	}
}

func TestIconSourcesAndColor(t *testing.T) {
	red := gc.Rgba{R: 255, G: 0, B: 0, A: 255}.Hsla()
	data := NewIcon(icons.IconCheck).Data([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 12h16" stroke="currentColor"/></svg>`)).TextColor(red)
	if data.name != "" || data.data == nil {
		t.Fatalf("Data() did not replace named source: name=%q data=%v", data.name, data.data != nil)
	}
	if data.color == nil || *data.color != red {
		t.Fatal("TextColor did not set the color")
	}
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return data })
	b := iconBounds(t, win, data)
	if b.Size.Width.AsF32() <= 0 {
		t.Fatalf("data icon bounds = %v, want non-zero (theme font size fallback)", b)
	}

	path := IconFromPath("icons/check.svg")
	win2 := openEditorWindow(t, func(*gpui.Window) gpui.Element { return path })
	_ = iconBounds(t, win2, path) // missing asset draws nothing but must not panic

	empty := EmptyIcon()
	win3 := openEditorWindow(t, func(*gpui.Window) gpui.Element { return empty })
	_ = iconBounds(t, win3, empty)
}

func TestIconRotateReplacesTransform(t *testing.T) {
	ic := NewIcon(icons.IconCheck).Rotate(1.57)
	if ic.transform == nil || ic.transform.Rotate == 0 {
		t.Fatal("Rotate did not set a rotation transform")
	}
	t2 := elements.SvgRotate(geometry.Radians(0))
	ic.Transform(t2)
	if ic.transform == nil || ic.transform.Rotate != 0 {
		t.Fatalf("Transform did not replace rotation: %+v", ic.transform)
	}
}

func TestIconResolver(t *testing.T) {
	defer SetIconResolver(nil)
	var asked []string
	SetIconResolver(func(path string) string {
		asked = append(asked, path)
		if path == string(icons.IconCheck) {
			return string(icons.IconX)
		}
		return ""
	})
	if got := ResolveIconPath(string(icons.IconCheck)); got != string(icons.IconX) {
		t.Fatalf("ResolveIconPath(check) = %q, want x", got)
	}
	if got := ResolveIconPath("icons/check.svg"); got != "icons/check.svg" {
		t.Fatalf("ResolveIconPath(path) = %q, want unchanged", got)
	}
	if len(asked) != 2 {
		t.Fatalf("resolver asked %v, want 2 calls", asked)
	}

	// Named build goes through the resolver and falls back to the
	// original when the answer is not a registered icon.
	SetIconResolver(func(string) string { return "no-such-icon" })
	ic := NewIcon(icons.IconCheck)
	win := openEditorWindow(t, func(*gpui.Window) gpui.Element { return ic })
	_ = iconBounds(t, win, ic) // must not panic; original icon kept
}
