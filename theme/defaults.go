package theme

import (
	"encoding/json"
	"fmt"
	"strings"

	gc "github.com/FlameInTheDark/go-gpui/color"
)

// themeFile is the kit / editor theme JSON document:
//
//	{"name": "...", "themes": [{"name": "Catppuccin Mocha", "mode": "dark",
//	 "colors": {"background": "#181825", ...}}]}
type themeFile struct {
	Name   string       `json:"name"`
	Themes []themeEntry `json:"themes"`
}

type themeEntry struct {
	Name      string            `json:"name"`
	Mode      string            `json:"mode"`
	Colors    map[string]string `json:"colors"`
	Highlight *highlightEntry   `json:"highlight"`
}

// syntaxEntry is one token style in a theme's highlight.syntax block.
type syntaxEntry struct {
	Color      string          `json:"color"`
	FontStyle  string          `json:"font_style"`
	FontWeight json.RawMessage `json:"font_weight"`
}

// highlightEntry is the editor highlight block of a theme document.
type highlightEntry struct {
	EditorForeground           string                 `json:"editor.foreground"`
	EditorBackground           string                 `json:"editor.background"`
	EditorActiveLineBackground string                 `json:"editor.active_line.background"`
	EditorLineNumber           string                 `json:"editor.line_number"`
	EditorActiveLineNumber     string                 `json:"editor.active_line_number"`
	EditorInvisible            string                 `json:"editor.invisible"`
	Syntax                     map[string]syntaxEntry `json:"syntax"`
}

// applyHighlight copies one theme's highlight block onto t.
func (t *Theme) applyHighlight(h *highlightEntry) error {
	if h == nil {
		return nil
	}
	set := func(dst *gc.Hsla, value, label string) error {
		if value == "" {
			return nil
		}
		c, err := ParseColor(value)
		if err != nil {
			return fmt.Errorf("theme %q %s: %w", t.Name, label, err)
		}
		*dst = c
		return nil
	}
	pairs := []struct {
		dst   *gc.Hsla
		value string
		label string
	}{
		{&t.EditorForeground, h.EditorForeground, "highlight.editor.foreground"},
		{&t.EditorBackground, h.EditorBackground, "highlight.editor.background"},
		{&t.EditorActiveLineBackground, h.EditorActiveLineBackground, "highlight.editor.active_line.background"},
		{&t.EditorLineNumber, h.EditorLineNumber, "highlight.editor.line_number"},
		{&t.EditorActiveLineNumber, h.EditorActiveLineNumber, "highlight.editor.active_line_number"},
		{&t.EditorInvisible, h.EditorInvisible, "highlight.editor.invisible"},
	}
	for _, p := range pairs {
		if err := set(p.dst, p.value, p.label); err != nil {
			return err
		}
	}
	if len(h.Syntax) > 0 {
		syntax := make(map[string]SyntaxStyle, len(h.Syntax))
		for name, entry := range h.Syntax {
			var style SyntaxStyle
			if entry.Color != "" {
				c, err := ParseColor(entry.Color)
				if err != nil {
					return fmt.Errorf("theme %q highlight.syntax.%s: %w", t.Name, name, err)
				}
				style.Color = c
				style.HasColor = true
			}
			switch strings.ToLower(entry.FontStyle) {
			case "italic":
				style.Italic = true
			case "underline":
				style.Underline = true
			}
			if weightIsBold(entry.FontWeight) {
				style.Bold = true
			}
			syntax[name] = style
		}
		t.Syntax = syntax
	}
	return nil
}

// weightIsBold reports whether a JSON font_weight value is 600 or heavier.
func weightIsBold(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	s := strings.TrimSpace(strings.Trim(strings.TrimSpace(string(raw)), `"`))
	if s == "bold" || s == "bolder" {
		return true
	}
	var n float64
	if err := json.Unmarshal([]byte(s), &n); err == nil {
		return n >= 600
	}
	return false
}

// ParseFile parses a the kit/editor theme JSON document and returns one Theme
// per entry, resolved. Unknown color keys are ignored; unknown color values
// fail the parse.
func ParseFile(data []byte) ([]*Theme, error) {
	var f themeFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("theme: bad JSON: %w", err)
	}
	if len(f.Themes) == 0 {
		return nil, fmt.Errorf("theme: document has no themes")
	}
	out := make([]*Theme, 0, len(f.Themes))
	for _, e := range f.Themes {
		t := &Theme{
			Name: e.Name,
			Mode: Mode(e.Mode),
		}
		if t.Mode != ModeDark {
			t.Mode = ModeLight
		}
		for key, val := range e.Colors {
			c, err := ParseColor(val)
			if err != nil {
				return nil, fmt.Errorf("theme %q: %w", e.Name, err)
			}
			t.applyToken(key, c)
		}
		if err := t.applyHighlight(e.Highlight); err != nil {
			return nil, err
		}
		t.Resolve()
		out = append(out, t)
	}
	return out, nil
}

// ParseDefaultFile parses the component default-theme.json dialect: a file
// whose top-level keys include "name", "themes" like ParseFile, or a bare
// {"name": ..., "mode": ..., "colors": {...}} single entry.
func ParseDefaultFile(data []byte) ([]*Theme, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, fmt.Errorf("theme: bad JSON: %w", err)
	}
	if _, ok := probe["themes"]; ok {
		return ParseFile(data)
	}
	var e themeEntry
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("theme: bad JSON: %w", err)
	}
	if e.Colors == nil {
		return nil, fmt.Errorf("theme: document has no colors")
	}
	mode := e.Mode
	if mode == "" {
		mode = "light"
	}
	t := &Theme{Name: e.Name, Mode: Mode(mode)}
	for key, val := range e.Colors {
		c, err := ParseColor(val)
		if err != nil {
			return nil, fmt.Errorf("theme %q: %w", e.Name, err)
		}
		t.applyToken(key, c)
	}
	if err := t.applyHighlight(e.Highlight); err != nil {
		return nil, err
	}
	t.Resolve()
	return []*Theme{t}, nil
}

// Light is the built-in default light theme, mirroring the kit's default
// light tokens (Tailwind neutral scale).
func Light() *Theme {
	white := gc.White()
	neutral50 := Palette["neutral-50"]
	neutral100 := Palette["neutral-100"]
	neutral200 := Palette["neutral-200"]
	neutral300 := Palette["neutral-300"]
	neutral400 := Palette["neutral-400"]
	neutral500 := Palette["neutral-500"]
	neutral700 := Palette["neutral-700"]
	neutral800 := Palette["neutral-800"]
	neutral900 := Palette["neutral-900"]
	neutral950 := Palette["neutral-950"]
	t := &Theme{
		Name:                           "Default Light",
		Mode:                           ModeLight,
		Background:                     white,
		Foreground:                     neutral950,
		Border:                         neutral200,
		Ring:                           neutral400,
		Caret:                          neutral950,
		DragBorder:                     Palette["blue-500"],
		WindowBorder:                   neutral200,
		TitleBarBackground:             mustHex("#F8F8F8"),
		TitleBarBorder:                 neutral200,
		StatusBarBackground:            mustHex("#F8F8F8"),
		StatusBarBorder:                neutral200,
		GroupBoxBackground:             mustHex("#f5f5f5"),
		GroupBoxForeground:             neutral900,
		PrimaryBackground:              neutral900,
		PrimaryForeground:              neutral50,
		PrimaryHover:                   neutral800,
		PrimaryActive:                  neutral950,
		SecondaryBackground:            neutral200,
		SecondaryForeground:            neutral900,
		SecondaryHover:                 mustHex("#e5e5e5"),
		SecondaryActive:                neutral300,
		AccentBackground:               neutral100,
		AccentForeground:               neutral900,
		MutedBackground:                neutral100,
		MutedForeground:                neutral500,
		DangerBackground:               Palette["red-500"],
		DangerForeground:               neutral50,
		SuccessBackground:              Palette["green-500"],
		SuccessForeground:              neutral50,
		WarningBackground:              Palette["yellow-500"],
		WarningForeground:              neutral50,
		InfoBackground:                 Palette["cyan-500"],
		InfoForeground:                 neutral50,
		InputBorder:                    neutral200,
		Link:                           neutral950,
		LinkHover:                      neutral500,
		LinkActive:                     neutral950,
		ListBackground:                 white,
		ListEvenBackground:             mustHex("#fafafa"),
		ListHeadBackground:             mustHex("#fafafa"),
		ListActiveBackground:           mustHex("#bfdbfe33"),
		ListActiveBorder:               Palette["blue-400"],
		ListHoverBackground:            mustHex("#f5f5f5"),
		ListHighlightForeground:        Palette["blue-600"],
		TableBackground:                white,
		TableEvenBackground:            mustHex("#fafafa"),
		TableHeadBackground:            mustHex("#fafafa"),
		TableHeadForeground:            neutral500,
		TableActiveBackground:          mustHex("#bfdbfe33"),
		TableActiveBorder:              Palette["blue-400"],
		TableHoverBackground:           mustHex("#f5f5f5"),
		TableRowBorder:                 mustHex("#e5e5e5b3"),
		TabBackground:                  gc.TransparentBlack(),
		TabForeground:                  neutral700,
		TabActiveBackground:            white,
		TabActiveForeground:            neutral900,
		TabBarBackground:               mustHex("#f5f5f5"),
		TabBarSegmentedBackground:      mustHex("#f5f5f5"),
		PopoverBackground:              white,
		PopoverForeground:              neutral950,
		ScrollbarBackground:            mustHex("#fafafa00"),
		ScrollbarThumbBackground:       mustHex("#a3a3a3e6"),
		ScrollbarThumbHover:            mustHex("#a3a3a3"),
		SidebarBackground:              mustHex("#fafafa"),
		SidebarForeground:              neutral900,
		SidebarBorder:                  mustHex("#e5e5e5"),
		SidebarAccentBackground:        mustHex("#e5e5e5"),
		SidebarAccentForeground:        neutral900,
		SidebarPrimaryBackground:       neutral900,
		SidebarPrimaryForeground:       neutral50,
		SwitchBackground:               mustHex("#d4d4d4"),
		SkeletonBackground:             mustHex("#f5f5f5"),
		ProgressBarBackground:          neutral900,
		SliderBarBackground:            neutral900,
		SliderThumbBackground:          white,
		DropTargetBackground:           mustHex("#3b82f640"),
		DescriptionListLabelForeground: neutral900,
		Selection:                      mustHex("#55a0fc").Opacity(0.3),
		Overlay:                        gc.Black().Opacity(0.05),

		EditorForeground:           mustHex("#000000"),
		EditorBackground:           mustHex("#ffffff"),
		EditorActiveLineBackground: mustHex("#F5F5F5"),
		EditorLineNumber:           mustHex("#929292"),
		EditorActiveLineNumber:     mustHex("#000000"),
		EditorInvisible:            mustHex("#73737366"),
		Syntax:                     lightSyntax(),
	}
	applyPalette(t)
	t.Resolve()
	return t
}

// Dark is the built-in default dark theme, the lightness-inverted mirror of
// the light defaults.
func Dark() *Theme {
	neutral50 := Palette["neutral-50"]
	neutral100 := Palette["neutral-100"]
	neutral200 := Palette["neutral-200"]
	neutral400 := Palette["neutral-400"]
	neutral500 := Palette["neutral-500"]
	neutral600 := Palette["neutral-600"]
	neutral700 := Palette["neutral-700"]
	neutral800 := Palette["neutral-800"]
	neutral900 := Palette["neutral-900"]
	neutral950 := Palette["neutral-950"]
	t := &Theme{
		Name:                           "Default Dark",
		Mode:                           ModeDark,
		Background:                     neutral900,
		Foreground:                     neutral100,
		Border:                         neutral800,
		Ring:                           neutral600,
		Caret:                          neutral50,
		DragBorder:                     Palette["blue-500"],
		WindowBorder:                   neutral800,
		TitleBarBackground:             neutral950,
		TitleBarBorder:                 neutral800,
		StatusBarBackground:            neutral950,
		StatusBarBorder:                neutral800,
		GroupBoxBackground:             neutral800,
		GroupBoxForeground:             neutral100,
		PrimaryBackground:              neutral100,
		PrimaryForeground:              neutral900,
		PrimaryHover:                   neutral200,
		PrimaryActive:                  neutral50,
		SecondaryBackground:            neutral800,
		SecondaryForeground:            neutral100,
		SecondaryHover:                 neutral700,
		SecondaryActive:                neutral600,
		AccentBackground:               neutral800,
		AccentForeground:               neutral100,
		MutedBackground:                neutral800,
		MutedForeground:                neutral400,
		DangerBackground:               Palette["red-500"],
		DangerForeground:               neutral50,
		SuccessBackground:              Palette["green-600"],
		SuccessForeground:              neutral50,
		WarningBackground:              Palette["yellow-600"],
		WarningForeground:              neutral950,
		InfoBackground:                 Palette["cyan-600"],
		InfoForeground:                 neutral50,
		InputBorder:                    neutral700,
		Link:                           Palette["blue-400"],
		LinkHover:                      Palette["blue-300"],
		LinkActive:                     Palette["blue-500"],
		ListBackground:                 neutral900,
		ListEvenBackground:             neutral950,
		ListHeadBackground:             neutral800,
		ListActiveBackground:           Palette["blue-500"].Opacity(0.25),
		ListActiveBorder:               Palette["blue-500"],
		ListHoverBackground:            neutral800,
		ListHighlightForeground:        Palette["blue-400"],
		TableBackground:                neutral900,
		TableEvenBackground:            neutral950,
		TableHeadBackground:            neutral800,
		TableHeadForeground:            neutral400,
		TableActiveBackground:          Palette["blue-500"].Opacity(0.25),
		TableActiveBorder:              Palette["blue-500"],
		TableHoverBackground:           neutral800,
		TableRowBorder:                 neutral800,
		TabBackground:                  gc.TransparentBlack(),
		TabForeground:                  neutral400,
		TabActiveBackground:            neutral900,
		TabActiveForeground:            neutral100,
		TabBarBackground:               neutral950,
		TabBarSegmentedBackground:      neutral950,
		PopoverBackground:              neutral900,
		PopoverForeground:              neutral100,
		ScrollbarBackground:            gc.TransparentBlack(),
		ScrollbarThumbBackground:       neutral600,
		ScrollbarThumbHover:            neutral500,
		SidebarBackground:              neutral950,
		SidebarForeground:              neutral100,
		SidebarBorder:                  neutral800,
		SidebarAccentBackground:        neutral800,
		SidebarAccentForeground:        neutral100,
		SidebarPrimaryBackground:       neutral100,
		SidebarPrimaryForeground:       neutral900,
		SwitchBackground:               neutral700,
		SkeletonBackground:             neutral800,
		ProgressBarBackground:          neutral100,
		SliderBarBackground:            neutral100,
		SliderThumbBackground:          neutral900,
		DropTargetBackground:           Palette["blue-500"].Opacity(0.25),
		DescriptionListLabelForeground: neutral400,
		Selection:                      mustHex("#1d4ed8").Opacity(0.3),
		Overlay:                        gc.Black().Opacity(0.2),

		EditorForeground:           mustHex("#CACCCA"),
		EditorBackground:           mustHex("#0a0a0a"),
		EditorActiveLineBackground: mustHex("#171717"),
		EditorLineNumber:           mustHex("#8F8F8F"),
		EditorActiveLineNumber:     mustHex("#DDDDDD"),
		EditorInvisible:            mustHex("#73737366"),
		Syntax:                     darkSyntax(),
	}
	applyPalette(t)
	t.Resolve()
	return t
}

// applyPalette fills the base and chart tokens for the default themes.
func applyPalette(t *Theme) {
	t.Red = Palette["red-600"]
	t.RedLight = Palette["red-400"]
	t.Green = Palette["green-600"]
	t.GreenLight = Palette["green-400"]
	t.Yellow = Palette["yellow-600"]
	t.YellowLight = Palette["yellow-400"]
	t.Blue = Palette["blue-600"]
	t.BlueLight = Palette["blue-400"]
	t.Magenta = Palette["purple-600"]
	t.MagentaLight = Palette["purple-400"]
	t.Cyan = Palette["cyan-600"]
	t.CyanLight = Palette["cyan-400"]
	t.Orange = Palette["orange-600"]
	t.Chart1 = Palette["blue-300"]
	t.Chart2 = Palette["blue-500"]
	t.Chart3 = Palette["blue-600"]
	t.Chart4 = Palette["blue-700"]
	t.Chart5 = Palette["blue-800"]
	t.ChartBullish = Palette["green-600"]
	t.ChartBearish = Palette["red-600"]
	t.ChartGrid = t.Border.Opacity(0.6)
}

// lightSyntax is the default light theme's highlight.syntax block.
func lightSyntax() map[string]SyntaxStyle {
	return map[string]SyntaxStyle{
		"attribute":             {Color: mustHex("#957931"), HasColor: true},
		"boolean":               {Color: mustHex("#C5060B"), HasColor: true},
		"comment":               {Color: mustHex("#007fff"), HasColor: true},
		"comment.doc":           {Color: mustHex("#007fff"), HasColor: true},
		"constant":              {Color: mustHex("#C5060B"), HasColor: true},
		"constructor":           {Color: mustHex("#0433ff"), HasColor: true},
		"embedded":              {Color: mustHex("#333333"), HasColor: true},
		"emphasis":              {Italic: true},
		"emphasis.strong":       {Bold: true},
		"function":              {Color: mustHex("#0000A2"), HasColor: true},
		"keyword":               {Color: mustHex("#0433ff"), HasColor: true},
		"link_text":             {Color: mustHex("#0000A2"), HasColor: true},
		"link_uri":              {Color: mustHex("#6A7293"), HasColor: true, Italic: true},
		"number":                {Color: mustHex("#0433ff"), HasColor: true},
		"string":                {Color: mustHex("#036A07"), HasColor: true},
		"string.escape":         {Color: mustHex("#036A07"), HasColor: true},
		"string.regex":          {Color: mustHex("#036A07"), HasColor: true},
		"string.special":        {Color: mustHex("#d21f07"), HasColor: true},
		"string.special.symbol": {Color: mustHex("#d21f07"), HasColor: true},
		"tag":                   {Color: mustHex("#0433ff"), HasColor: true},
		"text.literal":          {Color: mustHex("#6F42C1"), HasColor: true},
		"text.code.span":        {Color: mustHex("#6F42C1"), HasColor: true},
		"title":                 {Color: mustHex("#0433FF"), HasColor: true},
		"type":                  {Color: mustHex("#6f42c1"), HasColor: true},
		"property":              {Color: mustHex("#333333"), HasColor: true},
		"variable":              {Color: mustHex("#333333"), HasColor: true},
		"variable.special":      {Color: mustHex("#C5060B"), HasColor: true},
	}
}

// darkSyntax is the default dark theme's highlight.syntax block.
func darkSyntax() map[string]SyntaxStyle {
	return map[string]SyntaxStyle{
		"attribute":             {Color: mustHex("#7FAEF9"), HasColor: true},
		"boolean":               {Color: mustHex("#CC9E00"), HasColor: true},
		"comment":               {Color: mustHex("#9D9D9D"), HasColor: true},
		"comment.doc":           {Color: mustHex("#9D9D9D"), HasColor: true},
		"constant":              {Color: mustHex("#CC9E00"), HasColor: true},
		"constructor":           {Color: mustHex("#CBA6F7"), HasColor: true},
		"embedded":              {Color: mustHex("#CACCCA"), HasColor: true},
		"emphasis":              {Italic: true},
		"emphasis.strong":       {Bold: true},
		"function":              {Color: mustHex("#B3C5F3"), HasColor: true},
		"keyword":               {Color: mustHex("#87B1F6"), HasColor: true},
		"link_text":             {Color: mustHex("#419CFF"), HasColor: true},
		"link_uri":              {Color: mustHex("#7faef9"), HasColor: true, Italic: true},
		"number":                {Color: mustHex("#CC9E00"), HasColor: true},
		"string":                {Color: mustHex("#A3E09F"), HasColor: true},
		"string.escape":         {Color: mustHex("#68DC7C"), HasColor: true},
		"string.regex":          {Color: mustHex("#68DC7C"), HasColor: true},
		"string.special":        {Color: mustHex("#A3E09F"), HasColor: true},
		"string.special.symbol": {Color: mustHex("#A3E09F"), HasColor: true},
		"tag":                   {Color: mustHex("#419CFF"), HasColor: true},
		"text.literal":          {Color: mustHex("#A3E09F"), HasColor: true},
		"text.code.span":        {Color: mustHex("#A3E09F"), HasColor: true},
		"title":                 {Color: mustHex("#CC9E00"), HasColor: true, Bold: true},
		"type":                  {Color: mustHex("#CBA6F7"), HasColor: true},
		"property":              {Color: mustHex("#BCC4E0"), HasColor: true},
		"variable.special":      {Color: mustHex("#419CFF"), HasColor: true},
	}
}
