package main

import (
	"testing"

	"github.com/FlameInTheDark/go-gpui-kit/component"
)

// collectPanels returns every panel id in the whole dock area.
func collectPanels(area *component.DockArea) []component.PanelID {
	var out []component.PanelID
	out = append(out, area.Center().Panels()...)
	for _, placement := range []string{component.DockLeft, component.DockBottom, component.DockRight} {
		if tree := area.DockTree(placement); tree != nil {
			out = append(out, tree.Panels()...)
		}
	}
	return out
}

// TestDefaultLayoutUsesDistinctPanelInstances guards against placing one
// PanelID in two regions: dragging such a tab moves the wrong copy and looks
// like a duplicated tab.
func TestDefaultLayoutUsesDistinctPanelInstances(t *testing.T) {
	e := newExample()
	seen := map[component.PanelID]int{}
	for _, id := range collectPanels(e.area) {
		seen[id]++
		if seen[id] > 1 {
			t.Fatalf("panel %d is placed more than once", id)
		}
	}
	if len(seen) != 26 {
		t.Fatalf("placed panel count = %d, want 26", len(seen))
	}
}

// TestResetLayoutReusesPanelInstances checks that resetting the layout does
// not register fresh copies every time.
func TestResetLayoutReusesPanelInstances(t *testing.T) {
	e := newExample()
	before := len(e.area.Panels())
	e.defaultLayout()
	e.defaultLayout()
	if after := len(e.area.Panels()); after != before {
		t.Fatalf("registry grew from %d to %d panels across resets", before, after)
	}
}

// TestTogglingANameHidesEveryCopy checks the name-based visibility toggle:
// all placements showing Icon hide and show together.
func TestTogglingANameHidesEveryCopy(t *testing.T) {
	e := newExample()
	ids := e.instances("Icon")
	if len(ids) < 2 {
		t.Fatalf("Icon has %d instances, want at least 2", len(ids))
	}
	if got := e.hiddenLabel("Icon"); got != "Hide Icon" {
		t.Fatalf("initial label = %q, want Hide Icon", got)
	}
	e.togglePanel("Icon", nil)
	for _, id := range ids {
		if p := e.area.Panel(id); p == nil || !p.Hidden {
			t.Fatalf("panel %d not hidden after toggle", id)
		}
	}
	if got := e.hiddenLabel("Icon"); got != "Show Icon" {
		t.Fatalf("label after hide = %q, want Show Icon", got)
	}
	e.togglePanel("Icon", nil)
	for _, id := range ids {
		if p := e.area.Panel(id); p == nil || p.Hidden {
			t.Fatalf("panel %d not shown after second toggle", id)
		}
	}
}
