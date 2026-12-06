package component_test

import (
	"testing"

	kit "github.com/FlameInTheDark/go-gpui-kit/component"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/app"
	gc "github.com/FlameInTheDark/go-gpui/color"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// length builds a geometry.Length from logical pixels (test-local helper;
// the kit's px is unexported).
func length(v float32) geometry.Length { return geometry.LengthFromPixels(geometry.Px(v)) }

// ---------------------------------------------------------------------------
// (a) Carousel: page switch fires OnChange and Current updates.
//
// Geometry (window 400x300, root P_4 = 16px, carousel root spans x 16..384):
//
//	content row: chevron 32 wide, gap 8, page Flex1, gap 8, chevron 32 wide
//	 -> left chevron x 16..48, right chevron x 352..384, row y 16..48
//	 (page height 60 makes the row 60 tall: y 16..76)
//	dots row: gap 8 under the content row -> y 84..92; three 8px dots with
//	 gap 6 total 36px, centered in 368 -> x 182..218, dot centers x
//	 186 / 200 / 214, center y 88.
//
// ---------------------------------------------------------------------------
func TestExtraCarouselPageSwitch(t *testing.T) {
	changed := []int{}
	page := func(n string) gpui.Element {
		d := elements.NewDiv().W(length(200)).H(length(60))
		d.StyleRef().BgColor(theme.Global().MutedBackground)
		d.Child(elements.NewText(n))
		return d
	}
	carousel := kit.NewCarousel(page("one"), page("two"), page("three")).
		ShowDots(true).
		OnChange(func(ix int, w *gpui.Window) { changed = append(changed, ix) })
	if carousel.Current() != 0 {
		t.Fatalf("initial Current() = %d, want 0", carousel.Current())
	}
	win := ctrlOpenWindow(t, geometry.SizePixels(400, 300),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(carousel)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}

	// Right chevron: center of the 32px button at the row's right edge.
	ctrlClick(win.hw, geometry.PointPixels(368, 32))
	if carousel.Current() != 1 {
		t.Fatalf("after right chevron Current() = %d, want 1", carousel.Current())
	}
	if len(changed) != 1 || changed[0] != 1 {
		t.Fatalf("OnChange fired %v, want [1]", changed)
	}

	// Third dot jumps straight to page 2.
	ctrlClick(win.hw, geometry.PointPixels(214, 88))
	if carousel.Current() != 2 {
		t.Fatalf("after dot click Current() = %d, want 2", carousel.Current())
	}
	if len(changed) != 2 || changed[1] != 2 {
		t.Fatalf("OnChange fired %v, want [..., 2]", changed)
	}

	// Left chevron goes back one page.
	ctrlClick(win.hw, geometry.PointPixels(32, 32))
	if carousel.Current() != 1 {
		t.Fatalf("after left chevron Current() = %d, want 1", carousel.Current())
	}

	// The disabled chevron at the last page must be inert (no loop).
	carousel.ScrollTo(2)
	win.w.Draw()
	// The disabled right chevron on the last page must be inert: Current
	// stays and OnChange does NOT fire again (the left-chevron click in the
	// previous step already appended the third event).
	before := len(changed)
	ctrlClick(win.hw, geometry.PointPixels(368, 32))
	if carousel.Current() != 2 {
		t.Fatalf("right chevron on last page moved to %d, want 2", carousel.Current())
	}
	if len(changed) != before {
		t.Fatalf("disabled chevron fired OnChange: %v", changed)
	}
	win.hw.Close()
}

// ---------------------------------------------------------------------------
// (b) List: row click fires the handler and toggles the entry's selection.
//
// Geometry (window 400x300, root P_4 = 16px, rows 32 high with gap 2):
//
//	row 1 y 16..48, row 2 y 50..82, disabled row 3 y 84..116.
//
// ---------------------------------------------------------------------------
func TestExtraListRowClickTogglesSelection(t *testing.T) {
	clicks := 0
	first := kit.NewListEntry("First")
	first.OnMouseClick(func(_ gpui.ClickEvent, w *gpui.Window) { clicks++ })
	second := kit.NewListEntry("Second").SubLabel("the second row").SecondaryLabel("2")
	third := kit.NewListEntry("Third").Disabled()

	selected := -1
	list := kit.NewList().AddItems(first, second, third).
		OnSelect(func(ix int, e *kit.ListEntry, w *gpui.Window) { selected = ix })

	win := ctrlOpenWindow(t, geometry.SizePixels(400, 300),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(list)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}

	ctrlClick(win.hw, geometry.PointPixels(100, 32))
	if clicks != 1 {
		t.Fatalf("row clicks = %d, want 1", clicks)
	}
	if selected != 0 {
		t.Fatalf("OnSelect index = %d, want 0", selected)
	}
	if !first.IsSelected() {
		t.Fatal("row 1 should be selected after the first click")
	}

	ctrlClick(win.hw, geometry.PointPixels(100, 32))
	if clicks != 2 {
		t.Fatalf("row clicks = %d, want 2", clicks)
	}
	if first.IsSelected() {
		t.Fatal("row 1 should be deselected after the second click")
	}

	// The second row toggles through OnSelect as well.
	ctrlClick(win.hw, geometry.PointPixels(100, 66))
	if selected != 1 || !second.IsSelected() {
		t.Fatalf("row 2 not selected: selected=%d second=%v", selected, second.IsSelected())
	}

	// The disabled row never fires.
	ctrlClick(win.hw, geometry.PointPixels(100, 100))
	if clicks != 2 {
		t.Fatalf("disabled row fired clicks = %d, want 2", clicks)
	}
	if third.IsSelected() {
		t.Fatal("disabled row became selected")
	}
	win.hw.Close()
}

// ---------------------------------------------------------------------------
// (c) CodeBlock + Highlight: Go code with a string and a comment produces
// multiple distinctly-styled runs; the block renders painted quads.
// ---------------------------------------------------------------------------
func TestExtraCodeBlockAndHighlight(t *testing.T) {
	code := "package main\n\nimport \"fmt\"\n\n// hello prints a greeting\nfunc hello() {\n\tfmt.Println(\"hello world\")\n}\n"
	runs := kit.Highlight(code, "go", theme.Global())
	if len(runs) == 0 {
		t.Fatal("Highlight produced no runs")
	}
	total := 0
	distinct := map[gc.Hsla]bool{}
	for _, r := range runs {
		total += r.Len
		distinct[r.Color] = true
	}
	if total != len(code) {
		t.Fatalf("run lengths sum to %d, want %d (byte coverage)", total, len(code))
	}
	if len(distinct) < 2 {
		t.Fatalf("Highlight produced %d distinct styles, want >= 2 for keyword/string/comment code", len(distinct))
	}

	for _, sample := range []struct {
		lang string
		code string
	}{
		{"rust", "fn main() { let x = 1; } // note\n"},
		{"toml", "name = \"demo\" # note\n"},
	} {
		runs := kit.Highlight(sample.code, sample.lang, theme.Global())
		total, styles := 0, map[gc.Hsla]bool{}
		for _, r := range runs {
			total += r.Len
			styles[r.Color] = true
		}
		if total != len(sample.code) {
			t.Fatalf("%s: run lengths sum to %d, want %d", sample.lang, total, len(sample.code))
		}
		if len(styles) < 2 {
			t.Fatalf("%s: Highlight produced %d distinct styles, want >= 2", sample.lang, len(styles))
		}
	}

	unknown := kit.Highlight(code, "zzz-not-a-language", theme.Global())
	if len(unknown) != 1 || unknown[0].Len != len(code) {
		t.Fatalf("unknown language should yield one plain run, got %d runs", len(unknown))
	}

	block := kit.NewCodeBlock(code).Language("go").Width(360)
	win := ctrlOpenWindow(t, geometry.SizePixels(400, 300),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(block)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}
	if len(win.w.PaintedQuads()) == 0 {
		t.Fatal("CodeBlock painted no quads")
	}
	if ctrlNonWhite(win.hw) == 0 {
		t.Fatal("CodeBlock painted nothing but background")
	}
	win.hw.Close()
}

// ---------------------------------------------------------------------------
// (d) Questionnaire: submit validates, SetAnswer fills answers, submit
// collects them.
//
// Geometry (window 400x300, root P_4 = 16px, questionnaire gap 12; all rows
// have fixed heights: title 28, label 24, radio rows 28 gap 4, input 32,
// submit button 32):
//
//	title y 16..44
//	q1 label y 56..80, options y 84..112 and 116..144
//	q2 label y 156..180, input y 184..216
//	submit y 228..260 -> click (45, 244) inside the primary button.
//
// ---------------------------------------------------------------------------
func TestExtraQuestionnaireSubmitCollectsAnswers(t *testing.T) {
	submitted := 0
	var got map[string]string
	q := kit.NewQuestionnaire("Survey").
		AddQuestion("color", "Favorite color", "Red", "Blue").
		AddTextInput("name", "Your name").
		OnSubmit(func(answers map[string]string, w *gpui.Window) {
			submitted++
			got = answers
		})
	if len(q.Answers()) != 0 {
		t.Fatal("fresh questionnaire should have no answers")
	}

	win := ctrlOpenWindow(t, geometry.SizePixels(400, 300),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(q)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}

	// Submitting with unanswered questions must not fire OnSubmit.
	ctrlClick(win.hw, geometry.PointPixels(45, 244))
	if submitted != 0 {
		t.Fatalf("OnSubmit fired %d times before answers", submitted)
	}

	q.SetAnswer("color", "Blue")
	q.SetAnswer("name", "Ada")
	win.w.Draw()

	ctrlClick(win.hw, geometry.PointPixels(45, 244))
	if submitted != 1 {
		t.Fatalf("OnSubmit fired %d times after answering, want 1", submitted)
	}
	if got["color"] != "Blue" || got["name"] != "Ada" {
		t.Fatalf("submitted answers = %v, want color=Blue name=Ada", got)
	}
	if a := q.Answers(); a["color"] != "Blue" || a["name"] != "Ada" {
		t.Fatalf("Answers() = %v, want color=Blue name=Ada", a)
	}
	win.hw.Close()
}

// ---------------------------------------------------------------------------
// (e) Setting row + SettingsGroup: the row renders its control element and
// the titled group wraps the rows.
// ---------------------------------------------------------------------------
func TestExtraSettingRendersControl(t *testing.T) {
	toggle := kit.NewToggle("Enabled")
	row := kit.NewSetting("Dark mode").Description("Use the dark theme").Control(toggle).Bordered()
	inputRow := kit.NewSetting("Font size").Control(kit.NewInput().Width(120))
	group := kit.SettingsGroup("Preferences", row, inputRow)

	win := ctrlOpenWindow(t, geometry.SizePixels(400, 300),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(group)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}
	if len(win.w.PaintedQuads()) == 0 {
		t.Fatal("settings group painted no quads")
	}
	if ctrlNonWhite(win.hw) == 0 {
		t.Fatal("settings group painted nothing but background")
	}
	win.hw.Close()
}

// ---------------------------------------------------------------------------
// Clipboard: CopyToClipboard writes through the platform backend and the
// ClipboardButton copies on click (headless keeps an in-memory clipboard).
// ---------------------------------------------------------------------------
func TestExtraClipboardCopies(t *testing.T) {
	btn := kit.ClipboardButton("Copy snippet", func(w *gpui.Window) string { return "snippet text" }, nil)
	win := ctrlOpenWindow(t, geometry.SizePixels(400, 300),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().Child(btn)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}

	// Direct copy through the window's platform backend.
	kit.CopyToClipboard(win.w, "direct text")
	item, ok := win.hp.ReadClipboard()
	if !ok || item.Text != "direct text" {
		t.Fatalf("ReadClipboard = (%q, %v), want direct text", item.Text, ok)
	}

	// The button copies via its getter. Geometry: root P_4 puts the button
	// at (16, 16); the small ghost button is 26 high and ~30 wide.
	ctrlClick(win.hw, geometry.PointPixels(30, 29))
	item, ok = win.hp.ReadClipboard()
	if !ok || item.Text != "snippet text" {
		t.Fatalf("button copy = (%q, %v), want snippet text", item.Text, ok)
	}
	win.hw.Close()
}

// ---------------------------------------------------------------------------
// LiveRegion + RichText: the hidden live region carries its text without
// painting, and RichText compiles highlights into colored runs.
// ---------------------------------------------------------------------------
func TestExtraLiveRegionAndRichText(t *testing.T) {
	lr := kit.NewLiveRegion().Politeness(kit.LiveAssertive)
	lr.SetText("Saved 3 files")
	if lr.Text() != "Saved 3 files" {
		t.Fatalf("Text() = %q", lr.Text())
	}
	if lr.PolitenessLevel() != kit.LiveAssertive {
		t.Fatal("PolitenessLevel should report assertive")
	}

	rt := kit.NewRichText("go is fast and go is fun").
		WithTextColor(theme.Global().Foreground).
		WithTextSize(14).
		WithFontWeight(500).
		WithHighlight("go", gc.HSLA(0.35, 0.6, 0.5, 0.35))

	win := ctrlOpenWindow(t, geometry.SizePixels(400, 300),
		func(w *gpui.Window, cx *app.App) gpui.Element {
			return elements.NewDiv().Flex().FlexCol().P_4().Size_Full().
				Child(rt).
				Child(lr)
		})
	if win.hw == nil {
		t.Fatal("no headless window")
	}
	if ctrlNonWhite(win.hw) == 0 {
		t.Fatal("rich text painted nothing")
	}
	win.hw.Close()
}

// TestExtraSheetCloseBehavior opens a right-hand sheet and checks that the
// dimming backdrop closes it while clicks inside the panel do not.
func TestExtraSheetCloseBehavior(t *testing.T) {
	sheet := kit.NewSheet(elements.NewText("panel body")).Title("Settings").Width(220).Open(true).
		Footer(elements.NewText("footer"))
	closes := 0
	sheet.OnOpenChange(func(open bool, w *gpui.Window) {
		if !open {
			closes++
		}
	})
	_, win, hw := dataOpenWindow(t, 400, 300, func(w *gpui.Window, cx *app.App) gpui.Element {
		return elements.NewDiv().Size_Full().Child(sheet)
	})

	_, _, _, a := dataPixelAt(t, hw, 60, 150)
	if a == 0 {
		t.Fatalf("backdrop did not render over the window")
	}
	// Right-hand panel spans x 180..400; a click there must stay inside.
	dataClick(hw, 300, 150)
	if !sheet.IsOpen() {
		t.Fatalf("click inside the panel closed the sheet")
	}

	dataClick(hw, 60, 150)
	if sheet.IsOpen() {
		t.Fatalf("backdrop click did not close the sheet")
	}
	if closes != 1 {
		t.Fatalf("OnOpenChange(close) fired %d times, want 1", closes)
	}

	// Re-open and check Overlay(false) leaves the page interactive: a click
	// outside the panel must not close the sheet.
	sheet.SetOpen(true)
	sheet.Overlay(false)
	win.Draw()
	dataClick(hw, 60, 150)
	if !sheet.IsOpen() {
		t.Fatalf("non-modal sheet closed on an outside click")
	}
}
