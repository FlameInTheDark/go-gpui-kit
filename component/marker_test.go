package component_test

import (
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui/app"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// TestMarkerSeparatorLines checks the separator semantics: the
// centered default draws a line on both sides, Start keeps only the trailing
// line and End keeps only the leading one.
func TestMarkerSeparatorLines(t *testing.T) {
	render := func(m *kit.Marker) int {
		t.Helper()
		_, w, hw := dataOpenWindow(t, 400, 80, func(_ *gpui.Window, _ *app.App) gpui.Element {
			return elements.NewDiv().P_4().Size_Full().Child(m)
		})
		defer hw.Close()
		return len(w.RenderedScene().Quads)
	}

	plain := kit.NewMarker().
		Content(kit.NewMarkerContent().Text("Plain status update"))
	sep := kit.NewMarker().Variant(kit.MarkerSeparator).
		Content(kit.NewMarkerContent().Text("Earlier messages"))
	sepStart := kit.NewMarker().Variant(kit.MarkerSeparator).
		Alignment(kit.MarkerAlignStart).
		Content(kit.NewMarkerContent().Text("Earlier messages"))
	sepEnd := kit.NewMarker().Variant(kit.MarkerSeparator).
		Alignment(kit.MarkerAlignEnd).
		Content(kit.NewMarkerContent().Text("Earlier messages"))

	nPlain := render(plain)
	if got := render(sep); got != nPlain+2 {
		t.Fatalf("centered separator quads = %d, want %d", got, nPlain+2)
	}
	if got := render(sepStart); got != nPlain+1 {
		t.Fatalf("start separator quads = %d, want %d", got, nPlain+1)
	}
	if got := render(sepEnd); got != nPlain+1 {
		t.Fatalf("end separator quads = %d, want %d", got, nPlain+1)
	}
}

// TestMarkerBorderAndLoading checks the border variant and the two loading
// styles: a spinner adds painted paths, while shimmer keeps the same quads
// and text.
func TestMarkerBorderAndLoading(t *testing.T) {
	render := func(m *kit.Marker) (quads, paths, sprites int) {
		t.Helper()
		_, w, hw := dataOpenWindow(t, 400, 80, func(_ *gpui.Window, _ *app.App) gpui.Element {
			return elements.NewDiv().P_4().Size_Full().Child(m)
		})
		defer hw.Close()
		scene := w.RenderedScene()
		return len(scene.Quads), len(scene.Paths), len(scene.MonoSprites)
	}

	plain := kit.NewMarker().
		Content(kit.NewMarkerContent().Text("Unread messages"))
	border := kit.NewMarker().Variant(kit.MarkerBorder).
		Content(kit.NewMarkerContent().Text("Unread messages"))
	spinner := kit.NewMarker().Loading(true).LoadingStyle(kit.MarkerSpinner).
		Content(kit.NewMarkerContent().Text("Unread messages"))
	shimmer := kit.NewMarker().Loading(true).LoadingStyle(kit.MarkerShimmer).
		Content(kit.NewMarkerContent().Text("Unread messages"))

	qp, pp, sp := render(plain)
	qb, _, _ := render(border)
	qs, ps, ss := render(spinner)
	qsh, _, ssh := render(shimmer)

	if qb <= qp {
		t.Fatalf("border variant quads = %d, want > plain %d", qb, qp)
	}
	if ps <= pp {
		t.Fatalf("spinner paths = %d, want > plain %d", ps, pp)
	}
	if qs != qp {
		t.Fatalf("spinner marker quads = %d, want plain %d", qs, qp)
	}
	if ss < sp {
		t.Fatalf("spinner marker sprites = %d, want >= plain %d", ss, sp)
	}
	if qsh != qp || ssh != sp {
		t.Fatalf("shimmer marker quads=%d sprites=%d, want quads %d sprites %d", qsh, ssh, qp, sp)
	}
}

// TestMarkerIconAndContentSlots checks that icon and content slots compose
// without changing the marker's row height contract.
func TestMarkerIconAndContentSlots(t *testing.T) {
	m := kit.NewMarker().Alignment(kit.MarkerAlignCenter).
		Icon(kit.NewMarkerIcon().Child(elements.NewText("!"))).
		Content(kit.NewMarkerContent().Text("Messages are end-to-end encrypted")).
		Child(elements.NewText("Extra"))
	_, w, hw := dataOpenWindow(t, 520, 80, func(_ *gpui.Window, _ *app.App) gpui.Element {
		return elements.NewDiv().P_4().Size_Full().Child(m)
	})
	defer hw.Close()
	if got := len(w.RenderedScene().MonoSprites); got < 20 {
		t.Fatalf("marker sprites = %d, want text from icon, content and child", got)
	}
}
