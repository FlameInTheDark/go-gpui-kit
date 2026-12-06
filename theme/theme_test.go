package theme

import (
	"testing"

	gc "github.com/FlameInTheDark/go-gpui/color"
)

func TestDefaultsResolve(t *testing.T) {
	l := Light()
	l.Resolve()
	if l.PrimaryBackground.IsTransparent() || l.Foreground.IsTransparent() {
		t.Fatal("light theme left core tokens transparent")
	}
	d := Dark()
	d.Resolve()
	if d.Background.Equal(l.Background) {
		t.Fatal("dark and light backgrounds must differ")
	}
	if d.Mode != ModeDark || l.Mode != ModeLight {
		t.Fatal("modes must be light/dark")
	}
}

func TestParseColor(t *testing.T) {
	cases := []string{
		"#ffffff", "#000000", "#181825", "#181825AA", "#fff", "#fff8",
		"red-600", "neutral-200/60", "white", "black", "blue-400/50",
	}
	for _, c := range cases {
		if _, err := ParseColor(c); err != nil {
			t.Errorf("ParseColor(%q) = %v", c, err)
		}
	}
	if _, err := ParseColor("not-a-color"); err == nil {
		t.Error("expected error for unknown palette color")
	}
	v := Palette["red-600"]
	if v.IsTransparent() {
		t.Fatal("palette red-600 missing")
	}
}

func TestZedThemeFile(t *testing.T) {
	themes := embedded()
	if len(themes) < 10 {
		t.Fatalf("expected at least 10 embedded themes, got %d", len(themes))
	}
	names := Themes()
	if len(names) < len(themes) {
		t.Fatal("registry must contain every embedded theme")
	}
	// Spot check a known Catppuccin Mocha value: background #181825.
	found := false
	for _, th := range themes {
		if th.Name == "Catppuccin Mocha" {
			found = true
			want := gc.RGB(0x181825).Hsla()
			if !th.Background.Equal(want) {
				t.Fatalf("Catppuccin Mocha background = %v, want %v", th.Background, want)
			}
		}
	}
	if !found {
		t.Fatal("Catppuccin Mocha not embedded")
	}
}

func TestRegistry(t *testing.T) {
	if !SetByName("Default Dark") {
		t.Fatal("SetByName(Default Dark) failed")
	}
	if Global().Mode != ModeDark {
		t.Fatal("global theme did not switch to dark")
	}
	SetByName("Default Light")
	if Global().Mode != ModeLight {
		t.Fatal("global theme did not switch back to light")
	}
	if Get("does-not-exist") != nil {
		t.Fatal("Get must return nil for unknown names")
	}
}
