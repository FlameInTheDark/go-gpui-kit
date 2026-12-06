package component

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
)

var (
	mdCodeSpan   = regexp.MustCompile("`([^`]*)`")
	mdLink       = regexp.MustCompile(`\[([^\]]*)\]\(([^)]*)\)`)
	mdBoldAster  = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	mdBoldUnder  = regexp.MustCompile(`__([^_]+)__`)
	mdItalicStar = regexp.MustCompile(`\*([^*]+)\*`)
	mdItalicUnd  = regexp.MustCompile(`_([^_]+)_`)
	mdStrike     = regexp.MustCompile(`~~([^~]+)~~`)
)

// MarkdownInline strips inline Markdown markers from text so it can be shown
// in a plain label: code spans, links, emphasis and strikethrough.
func MarkdownInline(text string) string {
	text = mdCodeSpan.ReplaceAllString(text, "$1")
	text = mdLink.ReplaceAllString(text, "$1 ($2)")
	text = mdBoldAster.ReplaceAllString(text, "$1")
	text = mdBoldUnder.ReplaceAllString(text, "$1")
	text = mdStrike.ReplaceAllString(text, "$1")
	text = mdItalicStar.ReplaceAllString(text, "$1")
	text = mdItalicUnd.ReplaceAllString(text, "$1")
	return text
}

// Markdown renders a Markdown source document as themed elements. It is a
// deliberately small renderer: headings, paragraphs, lists, quotes, fenced
// code, tables and rules, enough for hover cards and bundled sample documents.
func Markdown(w *gpui.Window, src string) gpui.Element {
	t := theme.Active(w)
	col := elements.NewDiv().FlexCol().Gap_3().W_Full()

	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		switch {
		case strings.HasPrefix(trimmed, "```"):
			lang := strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			var code []string
			i++
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				code = append(code, lines[i])
				i++
			}
			block := NewCodeBlock(strings.Join(code, "\n"))
			if lang != "" {
				block.Language(lang)
			}
			col.Child(block)
		case strings.HasPrefix(trimmed, "#"):
			level := 0
			for level < len(trimmed) && trimmed[level] == '#' {
				level++
			}
			text := MarkdownInline(strings.TrimSpace(trimmed[level:]))
			label := NewLabel(text).SemiBold()
			switch level {
			case 1:
				label.Size(SizeXl)
			case 2:
				label.Size(SizeLg)
			case 3:
				label.Size(SizeMd)
			default:
				label.Size(SizeSm)
			}
			col.Child(label)
		case strings.HasPrefix(trimmed, ">"):
			quote := elements.NewDiv().FlexCol().Gap_2().P_2().W_Full().
				Child(NewLabel(MarkdownInline(strings.TrimSpace(trimmed[1:]))).Muted())
			quote.StyleRef().BorderL(abs(3))
			quote.StyleRef().SetBorderColor(t.Border)
			col.Child(quote)
		case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* "):
			var items []string
			for i < len(lines) {
				next := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(next, "- ") && !strings.HasPrefix(next, "* ") {
					break
				}
				items = append(items, strings.TrimSpace(next[2:]))
				i++
			}
			i--
			list := elements.NewDiv().FlexCol().Gap_2().W_Full()
			for _, item := range items {
				list.Child(elements.NewDiv().Flex().Gap_2().W_Full().
					Child(NewLabel("•").Muted()).
					Child(NewLabel(MarkdownInline(item))))
			}
			col.Child(list)
		case strings.HasPrefix(trimmed, "|"):
			var rows [][]string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				row := strings.Split(strings.Trim(strings.TrimSpace(lines[i]), "|"), "|")
				for j := range row {
					row[j] = strings.TrimSpace(row[j])
				}
				if !isMarkdownTableSeparator(row) {
					rows = append(rows, row)
				}
				i++
			}
			i--
			col.Child(markdownTable(rows))
		case trimmed == "---" || trimmed == "***" || trimmed == "___":
			rule := elements.NewDiv().W_Full().H(px(1))
			rule.StyleRef().BgColor(t.Border)
			col.Child(rule)
		case trimmed == "":
			continue
		default:
			var para []string
			for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
				para = append(para, strings.TrimSpace(lines[i]))
				i++
			}
			i--
			col.Child(NewLabel(MarkdownInline(strings.Join(para, " "))))
		}
	}
	return col
}

func isMarkdownTableSeparator(row []string) bool {
	for _, cell := range row {
		cell = strings.TrimSpace(cell)
		if cell == "" {
			continue
		}
		cell = strings.Trim(cell, ":-")
		if cell != "" {
			return false
		}
	}
	return len(row) > 0
}

func markdownTable(rows [][]string) gpui.Element {
	if len(rows) == 0 {
		return elements.NewDiv()
	}
	width := 0
	for _, row := range rows {
		if len(row) > width {
			width = len(row)
		}
	}
	cols := make([]TableColumn, width)
	for i := range cols {
		cols[i] = TableColumn{
			ID:     fmt.Sprintf("c%d", i),
			Header: "",
			Width:  float32(180),
		}
	}
	if len(rows[0]) == width {
		for i, cell := range rows[0] {
			cols[i].Header = MarkdownInline(cell)
		}
		rows = rows[1:]
	}
	tableRows := make([]TableRow, 0, len(rows))
	for r, row := range rows {
		cells := map[string]string{}
		for c := 0; c < width && c < len(row); c++ {
			cells[fmt.Sprintf("c%d", c)] = MarkdownInline(row[c])
		}
		tableRows = append(tableRows, TableRow{
			ID:    fmt.Sprintf("row-%d", r),
			Cells: cells,
		})
	}
	return NewTable(cols, tableRows).ZebraStripes().Bordered()
}
