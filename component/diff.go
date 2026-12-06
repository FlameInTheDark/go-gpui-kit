package component

import (
	"strconv"
	"strings"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
)

// Diff line kinds for DiffLine.Kind.
const (
	// DiffContext is an unchanged line (prefix " ").
	DiffContext = "context"
	// DiffAdd is an added line (prefix "+").
	DiffAdd = "add"
	// DiffDel is a removed line (prefix "-").
	DiffDel = "del"
	// DiffHunk is a hunk header line (prefix "@@").
	DiffHunk = "hunk"
)

// DiffLine is one line of a unified diff.
type DiffLine struct {
	// Kind is one of "context", "add", "del", "hunk".
	Kind string
	// Text is the line content without the leading diff marker.
	Text string
}

// ParseUnifiedDiff parses a unified diff patch into display lines. File
// headers ("---", "+++", "diff --git", "index", mode lines) and
// "\ No newline at end of file" markers are ignored; context, add, del and
// hunk lines are kept with their marker stripped from Text.
func ParseUnifiedDiff(text string) []DiffLine {
	lines := strings.Split(text, "\n")
	out := make([]DiffLine, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		switch {
		case strings.HasPrefix(line, "@@"):
			out = append(out, DiffLine{Kind: DiffHunk, Text: line})
		case strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---"):
			// File headers; ignore.
		case strings.HasPrefix(line, "diff --git"),
			strings.HasPrefix(line, "index "),
			strings.HasPrefix(line, "new file mode"),
			strings.HasPrefix(line, "deleted file mode"),
			strings.HasPrefix(line, "old mode"),
			strings.HasPrefix(line, "new mode"),
			strings.HasPrefix(line, "similarity index"),
			strings.HasPrefix(line, "rename "),
			strings.HasPrefix(line, "copy "),
			strings.HasPrefix(line, "Binary files"):
			// Extended headers; ignore.
		case strings.HasPrefix(line, "+"):
			out = append(out, DiffLine{Kind: DiffAdd, Text: line[1:]})
		case strings.HasPrefix(line, "-"):
			out = append(out, DiffLine{Kind: DiffDel, Text: line[1:]})
		case strings.HasPrefix(line, " "):
			out = append(out, DiffLine{Kind: DiffContext, Text: line[1:]})
		case line == "":
			// A trailing newline or a blank context line inside a hunk;
			// only the latter becomes context. A trailing empty split is
			// indistinguishable from a blank context line, and rendering
			// one extra empty context line is harmless.
			out = append(out, DiffLine{Kind: DiffContext, Text: ""})
		case strings.HasPrefix(line, "\\"):
			// "\ No newline at end of file"; ignore.
		}
	}
	return out
}

// parseHunkHeader reads the starting line numbers out of a "@@ -a, b +c, d @@"
// header (ranges are optional).
func parseHunkHeader(line string) (oldStart, newStart int, ok bool) {
	rest := strings.TrimPrefix(line, "@@")
	oldPart, after, found := strings.Cut(strings.TrimSpace(rest), " ")
	if !found {
		return 0, 0, false
	}
	newPart, _, _ := strings.Cut(strings.TrimSpace(after), " ")
	oldNum := strings.SplitN(strings.TrimPrefix(oldPart, "-"), ",", 2)[0]
	newNum := strings.SplitN(strings.TrimPrefix(newPart, "+"), ",", 2)[0]
	o, err1 := strconv.Atoi(strings.TrimSpace(oldNum))
	n, err2 := strconv.Atoi(strings.TrimSpace(newNum))
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return o, n, true
}

// defaultDiffFontSize is the body font size when FontSize was never set.
const defaultDiffFontSize float32 = 12

// fontWeightBold is the hunk-header weight.
const fontWeightBold = 700

// Diff renders a unified diff (the kit diff, condensed): monospace rows with
// line-number gutters, add/delete tinting and a scrollable viewport.
type Diff struct {
	lines           []DiffLine
	showLineNumbers bool
	wordWrap        bool
	fontSize        float32
	width           float32
	height          float32
	highlight       bool
	root            *elements.Div
}

// NewDiff creates a diff viewer for the given parsed lines. Highlighting is
// enabled by default.
func NewDiff(lines []DiffLine) *Diff {
	return &Diff{lines: lines, highlight: true, fontSize: defaultDiffFontSize}
}

// ShowLineNumbers renders the right-aligned line number gutter.
func (d *Diff) ShowLineNumbers() *Diff { d.showLineNumbers = true; return d }

// WordWrap wraps long lines at the viewport width (default: horizontal
// scrolling, no wrapping).
func (d *Diff) WordWrap() *Diff { d.wordWrap = true; return d }

// FontSize sets the body font size (default 12).
func (d *Diff) FontSize(size float32) *Diff {
	if size > 0 {
		d.fontSize = size
	}
	return d
}

// Width sets the viewport width in logical pixels (default: fill parent).
func (d *Diff) Width(w float32) *Diff { d.width = w; return d }

// Height sets the viewport height in logical pixels (default: fill parent).
func (d *Diff) Height(h float32) *Diff { d.height = h; return d }

// Highlight enables or disables add/delete tinting (default on).
func (d *Diff) Highlight(v bool) *Diff { d.highlight = v; return d }

// ElementID implements gpui.Element.
func (d *Diff) ElementID() gpui.ElementId {
	if d.root == nil {
		return gpui.ElementId{}
	}
	return d.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (d *Diff) RequestLayout(w *gpui.Window) { d.root = mountRoot(d.build(w), w) }

// Prepaint implements gpui.Element.
func (d *Diff) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(d.root, w, bounds)
}

// Paint implements gpui.Element.
func (d *Diff) Paint(w *gpui.Window) { d.root.Paint(w) }

func (d *Diff) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	viewport := elements.NewDiv()
	viewport.ID(idFor("diff", nil))
	st := viewport.StyleRef()
	st.Flex()
	st.FlexCol()
	st.OverflowYScroll()
	st.BgColor(t.Background)
	st.TextColor(t.Foreground)
	st.TextSize(geometry.PixelsLength(geometry.Px(d.fontSize)))
	st.FontFamily("monospace")
	if d.width > 0 {
		st.W(px(d.width))
	} else {
		st.W_Full()
	}
	if d.height > 0 {
		st.H(px(d.height))
	} else {
		st.H_Full()
	}
	if !d.wordWrap {
		// Long lines scroll horizontally instead of wrapping.
		st.OverflowXScroll()
	}

	content := elements.NewDiv()
	cs := content.StyleRef()
	cs.FlexCol()
	cs.MinW_0()
	if d.wordWrap {
		cs.W_Full()
	} else {
		// Size to the widest line so the horizontal scroll extent covers
		// the whole row content.
		cs.W_Auto()
	}

	oldNum, newNum := 1, 1
	for _, line := range d.lines {
		row := elements.NewDiv()
		row.ID(idFor("diff-line", line.Kind))
		rs := row.StyleRef()
		rs.Flex()
		rs.ItemsStart()
		rs.MinW_0()
		if d.wordWrap {
			rs.W_Full()
		}

		marker, text := "", line.Text
		switch line.Kind {
		case DiffHunk:
			rs.BgColor(t.MutedBackground)
			if o, n, ok := parseHunkHeader(line.Text); ok {
				oldNum, newNum = o, n
			}
		case DiffAdd:
			marker = "+"
			if d.highlight {
				rs.BgColor(t.GreenLight.Opacity(0.2))
			}
		case DiffDel:
			marker = "-"
			if d.highlight {
				rs.BgColor(t.RedLight.Opacity(0.2))
			}
		default: // context
			marker = " "
		}

		if d.showLineNumbers {
			gutter := elements.NewDiv()
			gs := gutter.StyleRef()
			gs.FlexNone()
			gs.W(px(44))
			gs.TextColor(t.MutedForeground)
			gs.TextSize(geometry.PixelsLength(geometry.Px(d.fontSize - 1)))
			gs.TextAlignRight()
			gs.Px(def(6))
			num := ""
			switch line.Kind {
			case DiffAdd:
				num = strconv.Itoa(newNum)
			case DiffDel:
				num = strconv.Itoa(oldNum)
			case DiffContext:
				num = strconv.Itoa(newNum)
			}
			gutter.Child(elements.NewText(num))
			row.Child(gutter)
		}

		if line.Kind == DiffHunk {
			// Hunk headers render raw and bold across the remaining width.
			row.Flex1()
			row.FontWeight(font.FontWeight(fontWeightBold))
			row.Child(elements.NewText(text))
			content.Child(row)
			continue
		}

		mk := elements.NewDiv()
		mks := mk.StyleRef()
		mks.FlexNone()
		mks.W(px(14))
		mks.TextColor(t.MutedForeground)
		mks.TextAlignCenter()
		mk.Child(elements.NewText(marker))
		row.Child(mk)

		body := elements.NewDiv()
		bos := body.StyleRef()
		bos.MinW_0()
		if d.wordWrap {
			bos.Flex1()
		}
		body.Child(elements.NewText(text))
		row.Child(body)
		content.Child(row)

		switch line.Kind {
		case DiffAdd:
			newNum++
		case DiffDel:
			oldNum++
		default: // context advances both
			oldNum++
			newNum++
		}
	}

	viewport.Child(content)
	return viewport
}
