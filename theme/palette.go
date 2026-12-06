package theme

import (
	"fmt"
	"strconv"
	"strings"

	gc "github.com/FlameInTheDark/go-gpui/color"
)

// Palette is the Tailwind color scale used by the kit theme files:
// keys are "<hue>-<shade>" (e.g. "red-600") plus "white" and "black".
// Values are the canonical Tailwind hex colors.
var Palette = map[string]gc.Hsla{}

func init() {
	// hue: canonical Tailwind shades 50..950.
	shades := []string{"50", "100", "200", "300", "400", "500", "600", "700", "800", "900", "950"}
	scales := map[string][11]string{
		"slate":   {"#f8fafc", "#f1f5f9", "#e2e8f0", "#cbd5e1", "#94a3b8", "#64748b", "#475569", "#334155", "#1e293b", "#0f172a", "#020617"},
		"gray":    {"#f9fafb", "#f3f4f6", "#e5e7eb", "#d1d5db", "#9ca3af", "#6b7280", "#4b5563", "#374151", "#1f2937", "#111827", "#030712"},
		"zinc":    {"#fafafa", "#f4f4f5", "#e4e4e7", "#d4d4d8", "#a1a1aa", "#71717a", "#52525b", "#3f3f46", "#27272a", "#18181b", "#09090b"},
		"neutral": {"#fafafa", "#f5f5f5", "#e5e5e5", "#d4d4d4", "#a3a3a3", "#737373", "#525252", "#404040", "#262626", "#171717", "#0a0a0a"},
		"stone":   {"#fafaf9", "#f5f5f4", "#e7e5e4", "#d6d3d1", "#a8a29e", "#78716c", "#57534e", "#44403c", "#292524", "#1c1917", "#0c0a09"},
		"red":     {"#fef2f2", "#fee2e2", "#fecaca", "#fca5a5", "#f87171", "#ef4444", "#dc2626", "#b91c1c", "#991b1b", "#7f1d1d", "#450a0a"},
		"orange":  {"#fff7ed", "#ffedd5", "#fed7aa", "#fdba74", "#fb923c", "#f97316", "#ea580c", "#c2410c", "#9a3412", "#7c2d12", "#431407"},
		"amber":   {"#fffbeb", "#fef3c7", "#fde68a", "#fcd34d", "#fbbf24", "#f59e0b", "#d97706", "#b45309", "#92400e", "#78350f", "#451a03"},
		"yellow":  {"#fefce8", "#fef9c3", "#fef08a", "#fde047", "#facc15", "#eab308", "#ca8a04", "#a16207", "#854d0e", "#713f12", "#422006"},
		"lime":    {"#f7fee7", "#ecfccb", "#d9f99d", "#bef264", "#a3e635", "#84cc16", "#65a30d", "#4d7c0f", "#3f6212", "#365314", "#1a2e05"},
		"green":   {"#f0fdf4", "#dcfce7", "#bbf7d0", "#86efac", "#4ade80", "#22c55e", "#16a34a", "#15803d", "#166534", "#14532d", "#052e16"},
		"emerald": {"#ecfdf5", "#d1fae5", "#a7f3d0", "#6ee7b7", "#34d399", "#10b981", "#059669", "#047857", "#065f46", "#064e3b", "#022c22"},
		"teal":    {"#f0fdfa", "#ccfbf1", "#99f6e4", "#5eead4", "#2dd4bf", "#14b8a6", "#0d9488", "#0f766e", "#115e59", "#134e4a", "#042f2e"},
		"cyan":    {"#ecfeff", "#cffafe", "#a5f3fc", "#67e8f9", "#22d3ee", "#06b6d4", "#0891b2", "#0e7490", "#155e75", "#164e63", "#083344"},
		"sky":     {"#f0f9ff", "#e0f2fe", "#bae6fd", "#7dd3fc", "#38bdf8", "#0ea5e9", "#0284c7", "#0369a1", "#075985", "#0c4a6e", "#082f49"},
		"blue":    {"#eff6ff", "#dbeafe", "#bfdbfe", "#93c5fd", "#60a5fa", "#3b82f6", "#2563eb", "#1d4ed8", "#1e40af", "#1e3a8a", "#172554"},
		"indigo":  {"#eef2ff", "#e0e7ff", "#c7d2fe", "#a5b4fc", "#818cf8", "#6366f1", "#4f46e5", "#4338ca", "#3730a3", "#312e81", "#1e1b4b"},
		"violet":  {"#f5f3ff", "#ede9fe", "#ddd6fe", "#c4b5fd", "#a78bfa", "#8b5cf6", "#7c3aed", "#6d28d9", "#5b21b6", "#4c1d95", "#2e1065"},
		"purple":  {"#faf5ff", "#f3e8ff", "#e9d5ff", "#d8b4fe", "#c084fc", "#a855f7", "#9333ea", "#7e22ce", "#6b21a8", "#581c87", "#3b0764"},
		"fuchsia": {"#fdf4ff", "#fae8ff", "#f5d0fe", "#f0abfc", "#e879f9", "#d946ef", "#c026d3", "#a21caf", "#86198f", "#701a75", "#4a044e"},
		"pink":    {"#fdf2f8", "#fce7f3", "#fbcfe8", "#f9a8d4", "#f472b6", "#ec4899", "#db2777", "#be185d", "#9d174d", "#831843", "#500724"},
		"rose":    {"#fff1f2", "#ffe4e6", "#fecdd3", "#fda4af", "#fb7185", "#f43f5e", "#e11d48", "#be123c", "#9f1239", "#881337", "#4c0519"},
	}
	for hue, scale := range scales {
		for i, hexv := range scale {
			Palette[hue+"-"+shades[i]] = mustHex(hexv)
		}
	}
	Palette["white"] = gc.White()
	Palette["black"] = gc.Black()
}

// mustHex parses a #rrggbb color; it panics on malformed input so a bad
// palette entry fails at build/startup, not mid-render.
func mustHex(s string) gc.Hsla {
	c, err := ParseColor(s)
	if err != nil {
		panic("theme: bad palette color " + s + ": " + err.Error())
	}
	return c
}

// ParseColor resolves a theme color value in any of the accepted formats:
// - "#rgb" / "#rgba" / "#rrggbb" / "#rrggbbaa"
// - "<hue>-<shade>" ("red-600"), optionally with "/opacity"
// ("neutral-200/60"), opacity 0..100 percent
// - "white" / "black"
// - "linear-gradient(<angle>, <color>, <color>)" (theme files use
// gradients for button and scrollbar fills; this implementation paints solid colors,
// so the first stop is used)
func ParseColor(v string) (gc.Hsla, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return gc.TransparentBlack(), nil
	}
	if strings.HasPrefix(strings.ToLower(v), "linear-gradient(") {
		return parseGradientStart(v)
	}
	if strings.HasPrefix(v, "#") {
		return parseHex(v)
	}
	// Optional opacity suffix.
	opacity := float32(1)
	if i := strings.LastIndex(v, "/"); i > 0 {
		pct, err := strconv.ParseFloat(v[i+1:], 32)
		if err != nil {
			return gc.Hsla{}, fmt.Errorf("theme: bad opacity %q in %q", v[i+1:], v)
		}
		opacity = clamp01(float32(pct) / 100.0)
		v = v[:i]
	}
	base, ok := Palette[v]
	if !ok {
		return gc.Hsla{}, fmt.Errorf("theme: unknown palette color %q", v)
	}
	return base.Opacity(opacity), nil
}

// parseGradientStart returns the first color stop of a linear-gradient value.
// Gradients are treated as their first stop because the Go renderer paints
// solid fills; this keeps gradient-only themes (Aurora) registered instead of
// rejecting the whole theme file.
func parseGradientStart(v string) (gc.Hsla, error) {
	open := strings.IndexByte(v, '(')
	inner := v[open+1:]
	if end := strings.LastIndexByte(inner, ')'); end >= 0 {
		inner = inner[:end]
	}
	for _, part := range strings.Split(inner, ",") {
		s := strings.TrimSpace(part)
		if s == "" {
			continue
		}
		l := strings.ToLower(s)
		if strings.HasPrefix(l, "to ") || strings.HasSuffix(l, "deg") ||
			strings.HasSuffix(l, "%") || strings.HasSuffix(l, "turn") {
			continue
		}
		return ParseColor(s)
	}
	return gc.TransparentBlack(), fmt.Errorf("theme: gradient %q has no color stop", v)
}

// parseHex implements #rgb, #rgba, #rrggbb and #rrggbbaa.
func parseHex(s string) (gc.Hsla, error) {
	hexv := s[1:]
	switch len(hexv) {
	case 3, 4:
		// Expand each digit to doubled form: #abc -> #aabbcc.
		hexv = string([]byte{
			hexv[0], hexv[0], hexv[1], hexv[1], hexv[2], hexv[2],
		}) + alphaSuffix(hexv)
	}
	n := len(hexv)
	if n != 6 && n != 8 {
		return gc.Hsla{}, fmt.Errorf("theme: bad hex color %q", s)
	}
	rv := uint32(hexDigit(hexv[0]))<<20 | uint32(hexDigit(hexv[1]))<<16
	gv := uint32(hexDigit(hexv[2]))<<12 | uint32(hexDigit(hexv[3]))<<8
	bv := uint32(hexDigit(hexv[4]))<<4 | uint32(hexDigit(hexv[5]))
	// gc.RGB expects 0xRRGGBB; alpha handled separately below.
	c := gc.RGB(rv | gv | bv).Hsla()
	if n == 8 {
		av := uint32(hexDigit(hexv[6]))<<4 | uint32(hexDigit(hexv[7]))
		c.A = float32(av) / 255.0
	}
	return c, nil
}

// alphaSuffix returns the alpha digit pair (doubled) for a 4-digit source,
// or "" for a 3-digit source.
func alphaSuffix(hexv string) string {
	if len(hexv) == 4 {
		return string([]byte{hexv[3], hexv[3]})
	}
	return ""
}

func hexDigit(c byte) uint32 {
	switch {
	case c >= '0' && c <= '9':
		return uint32(c - '0')
	case c >= 'a' && c <= 'f':
		return uint32(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return uint32(c-'A') + 10
	}
	return 0
}
