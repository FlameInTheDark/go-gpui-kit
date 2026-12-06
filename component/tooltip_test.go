package component

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

func styleAnchorBottomCenter() style.AnchorCorner { return style.AnchorCornerBottomCenter }

func hoverAt(win *gpui.Window, pos geometry.Point[geometry.Pixels]) {
	win.HandleInput(platform.MouseMoveEvent{Position: pos})
	win.Draw()
	win.Draw()
}

func centerOf(b geometry.Bounds[geometry.Pixels]) geometry.Point[geometry.Pixels] {
	return geometry.PointPixels(
		b.Origin.X.AsF32()+b.Size.Width.AsF32()/2,
		b.Origin.Y.AsF32()+b.Size.Height.AsF32()/2,
	)
}

// absAt positions an element at an absolute point inside a full-window root.
func absAt(x, y float32, child gpui.Element) *elements.Div {
	d := elements.NewDiv().Absolute().Top(px(y)).Left(px(x))
	d.Child(child)
	return d
}

func TestTooltipTopEdgeFlipsBelow(t *testing.T) {
	trigger := NewButton("Hover for tooltip").Variant(ButtonPrimary)
	tip := NewTooltipText(trigger, "This tooltip should appear below the trigger near the top edge.").
		Placement("top").Offset(4).OpenDelayMS(0)

	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		root := elements.NewDiv().Relative().Size_Full()
		root.Child(absAt(24, 8, tip))
		return root
	})

	tb := win.ElementBounds(trigger)
	hoverAt(win, centerOf(tb))
	if !tip.IsOpen() {
		t.Fatal("tooltip did not open on hover")
	}
	if tip.panelEl == nil {
		t.Fatal("tooltip panel was not built")
	}
	pb := win.ElementBounds(tip.panelEl)
	triggerBottom := tb.Origin.Y.AsF32() + tb.Size.Height.AsF32()
	gap := pb.Origin.Y.AsF32() - triggerBottom
	if pb.Origin.Y.AsF32() < triggerBottom-1 {
		t.Fatalf("panel top %v is above trigger bottom %v: tooltip did not flip below the trigger", pb.Origin.Y.AsF32(), triggerBottom)
	}
	if gap < 2 || gap > 8 {
		t.Fatalf("flipped gap = %v, want ~4 (offset preserved)", gap)
	}
}

func TestTooltipBottomEdgeFlipsAbove(t *testing.T) {
	trigger := NewButton("Hover me").Variant(ButtonPrimary)
	tip := NewTooltipText(trigger, "tip text").
		Placement("bottom").Offset(4).OpenDelayMS(0)

	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		root := elements.NewDiv().Relative().Size_Full()
		root.Child(absAt(24, 600-8-32, tip))
		return root
	})

	tb := win.ElementBounds(trigger)
	hoverAt(win, centerOf(tb))
	if !tip.IsOpen() || tip.panelEl == nil {
		t.Fatal("tooltip did not open")
	}
	pb := win.ElementBounds(tip.panelEl)
	panelBottom := pb.Origin.Y.AsF32() + pb.Size.Height.AsF32()
	gap := tb.Origin.Y.AsF32() - panelBottom
	if panelBottom > tb.Origin.Y.AsF32()+1 {
		t.Fatalf("panel bottom %v overlaps trigger top %v: tooltip did not flip above", panelBottom, tb.Origin.Y.AsF32())
	}
	if gap < 2 || gap > 8 {
		t.Fatalf("flipped gap = %v, want ~4", gap)
	}
}

func TestTooltipLeftRightCenteredAndFlip(t *testing.T) {
	trigger := NewButton("Hover me").Variant(ButtonPrimary)
	tip := NewTooltipText(trigger, "side tip").
		Placement("right").Offset(6).OpenDelayMS(0)

	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		root := elements.NewDiv().Relative().Size_Full()
		root.Child(absAt(300, 250, tip))
		return root
	})

	tb := win.ElementBounds(trigger)
	hoverAt(win, centerOf(tb))
	if !tip.IsOpen() || tip.panelEl == nil {
		t.Fatal("tooltip did not open")
	}
	pb := win.ElementBounds(tip.panelEl)
	triggerRight := tb.Origin.X.AsF32() + tb.Size.Width.AsF32()
	if gap := pb.Origin.X.AsF32() - triggerRight; gap < 4 || gap > 10 {
		t.Fatalf("right placement gap = %v, want ~6", gap)
	}
	tcY := tb.Origin.Y.AsF32() + tb.Size.Height.AsF32()/2
	pcY := pb.Origin.Y.AsF32() + pb.Size.Height.AsF32()/2
	if diff := pcY - tcY; diff < -3 || diff > 3 {
		t.Fatalf("right placement not vertically centered: panel centerY %v vs trigger %v", pcY, tcY)
	}

	// Left placement with no room on the left flips to the right side.
	trigger2 := NewButton("Edge").Variant(ButtonPrimary)
	tip2 := NewTooltipText(trigger2, "side tip").
		Placement("left").Offset(6).OpenDelayMS(0)
	win2 := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		root := elements.NewDiv().Relative().Size_Full()
		root.Child(absAt(24, 250, tip2))
		return root
	})
	tb2 := win2.ElementBounds(trigger2)
	hoverAt(win2, centerOf(tb2))
	if !tip2.IsOpen() || tip2.panelEl == nil {
		t.Fatal("second tooltip did not open")
	}
	pb2 := win2.ElementBounds(tip2.panelEl)
	tr2 := tb2.Origin.X.AsF32() + tb2.Size.Width.AsF32()
	if pb2.Origin.X.AsF32() < tr2-1 {
		t.Fatalf("left placement at left edge: panel left %v, want flipped right of trigger right %v", pb2.Origin.X.AsF32(), tr2)
	}
}

// TestTooltipShowsForStationaryCursor: with the pointer already parked
// over the trigger (no mouse move event), a later frame must still show
// the tooltip — hover is sampled at build time from the tracked mouse
// position.
func TestTooltipShowsForStationaryCursor(t *testing.T) {
	trigger := NewButton("Hover me").Variant(ButtonPrimary)
	tip := NewTooltipText(trigger, "tip text").
		Placement("bottom").OpenDelayMS(0).HideDelayMS(0)

	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		root := elements.NewDiv().Relative().Size_Full()
		root.Child(absAt(100, 200, tip))
		return root
	})

	center := centerOf(win.ElementBounds(trigger))
	// Park the cursor without dispatching any mouse event.
	win.SetMousePosition(center)
	win.Draw()
	win.Draw()
	if !tip.IsOpen() {
		t.Fatal("tooltip did not show for a stationary cursor parked over the trigger")
	}
	if tip.panelEl == nil {
		t.Fatal("panel not built for stationary cursor")
	}
	// Moving the tracked position away (no event) hides it again after
	// the hide delay is sampled... hide uses pendingHide via sampled
	// leave transition; draw until resolved.
	win.SetMousePosition(geometry.PointPixels(700, 500))
	win.Draw()
	win.Draw()
	if tip.IsOpen() {
		t.Fatal("tooltip still open after stationary cursor moved away (sampled leave)")
	}
}

func TestTooltipPressDismissesUntilLeave(t *testing.T) {
	trigger := NewButton("Hover me").Variant(ButtonPrimary)
	tip := NewTooltipText(trigger, "tip text").
		Placement("bottom").OpenDelayMS(0)

	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		root := elements.NewDiv().Relative().Size_Full()
		root.Child(absAt(100, 200, tip))
		return root
	})

	center := centerOf(win.ElementBounds(trigger))
	hoverAt(win, center)
	if !tip.IsOpen() {
		t.Fatal("tooltip did not open on hover")
	}
	// Press on the trigger dismisses it until the pointer leaves.
	win.HandleInput(platform.MouseDownEvent{Button: platform.ButtonLeft, Position: center, ClickCount: 1})
	win.HandleInput(platform.MouseUpEvent{Button: platform.ButtonLeft, Position: center, ClickCount: 1})
	win.Draw()
	if tip.IsOpen() {
		t.Fatal("tooltip still open after press on trigger")
	}
	win.HandleInput(platform.MouseMoveEvent{Position: center})
	win.Draw()
	if tip.IsOpen() {
		t.Fatal("tooltip reopened while pointer stayed on trigger after press")
	}
	// Leave and come back: it shows again.
	win.HandleInput(platform.MouseMoveEvent{Position: geometry.PointPixels(700, 500)})
	win.Draw()
	win.HandleInput(platform.MouseMoveEvent{Position: center})
	win.Draw()
	if !tip.IsOpen() {
		t.Fatal("tooltip did not reopen after leave + return")
	}
}

func TestTooltipGraceSwitchIsImmediate(t *testing.T) {
	trigA := NewButton("A").Variant(ButtonPrimary)
	tipA := NewTooltipText(trigA, "first").Placement("bottom").OpenDelayMS(0)
	trigB := NewButton("B").Variant(ButtonPrimary)
	tipB := NewTooltipText(trigB, "second").Placement("bottom").OpenDelayMS(5000)

	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		root := elements.NewDiv().Relative().Size_Full()
		root.Child(absAt(100, 200, tipA))
		root.Child(absAt(300, 200, tipB))
		return root
	})

	hoverAt(win, centerOf(win.ElementBounds(trigA)))
	if !tipA.IsOpen() {
		t.Fatal("tooltip A did not open")
	}
	// Moving straight to B shows it immediately (grace period), despite
	// B's long show delay.
	hoverAt(win, centerOf(win.ElementBounds(trigB)))
	if !tipB.IsOpen() {
		t.Fatal("tooltip B did not switch immediately within the grace period")
	}
}

func TestTooltipMaxWidthWraps(t *testing.T) {
	trigger := NewButton("Hover me").Variant(ButtonPrimary)
	tip := NewTooltipText(trigger, "Band AD_WBGT_20240621T00-20240621T23 - WBGT with a few more words to wrap around").
		Placement("bottom").OpenDelayMS(0).MaxWidth(120)

	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		root := elements.NewDiv().Relative().Size_Full()
		root.Child(absAt(100, 200, tip))
		return root
	})
	hoverAt(win, centerOf(win.ElementBounds(trigger)))
	if !tip.IsOpen() || tip.panelEl == nil {
		t.Fatal("tooltip did not open")
	}
	pb := win.ElementBounds(tip.panelEl)
	// Outer bounds include the 12px inset on each side plus surface padding.
	if pb.Size.Width.AsF32() > 120+24+20 {
		t.Fatalf("panel width = %v, want wrapped within MaxWidth 120 (+ insets)", pb.Size.Width.AsF32())
	}
	if pb.Size.Height.AsF32() < 50 {
		t.Fatalf("panel height = %v, want wrapped multi-line height", pb.Size.Height.AsF32())
	}
}

func TestButtonTooltipPlacementFlipsAtTopEdge(t *testing.T) {
	btn := NewButton("Hover for tooltip").Variant(ButtonPrimary).
		Tooltip("This tooltip should appear below the trigger near the top edge.").
		TooltipPlacement("top").TooltipShowDelay(0)

	win := openEditorWindow(t, func(*gpui.Window) gpui.Element {
		root := elements.NewDiv().Relative().Size_Full()
		root.Child(absAt(24, 8, btn))
		return root
	})

	tb := win.ElementBounds(btn)
	hoverAt(win, centerOf(tb))
	if btn.tip == nil {
		t.Fatal("button tooltip did not route through the kit Tooltip")
	}
	if !btn.tip.IsOpen() || btn.tip.panelEl == nil {
		t.Fatal("button tooltip did not open on hover")
	}
	pb := win.ElementBounds(btn.tip.panelEl)
	triggerBottom := tb.Origin.Y.AsF32() + tb.Size.Height.AsF32()
	if pb.Origin.Y.AsF32() < triggerBottom-1 {
		t.Fatalf("button tooltip panel top %v above trigger bottom %v: did not flip below", pb.Origin.Y.AsF32(), triggerBottom)
	}
}
