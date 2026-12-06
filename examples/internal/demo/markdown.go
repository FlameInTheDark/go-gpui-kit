package demo

import (
	"regexp"
	"strings"

	"github.com/FlameInTheDark/go-gpui"
	"github.com/FlameInTheDark/go-gpui-kit/component"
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
	htmlTag      = regexp.MustCompile(`<[^>]*>`)
)

var htmlEntities = strings.NewReplacer(
	"&nbsp;", " ",
	"&amp;", "&",
	"&lt;", "<",
	"&gt;", ">",
	"&quot;", `"`,
	"&#39;", "'",
	"&apos;", "'",
)

// Inline strips the inline Markdown markers from text so it can be shown in a
// plain Label: code spans, links, emphasis and strikethrough.
func Inline(text string) string {
	text = mdCodeSpan.ReplaceAllString(text, "$1")
	text = mdLink.ReplaceAllString(text, "$1 ($2)")
	text = mdBoldAster.ReplaceAllString(text, "$1")
	text = mdBoldUnder.ReplaceAllString(text, "$1")
	text = mdStrike.ReplaceAllString(text, "$1")
	text = mdItalicStar.ReplaceAllString(text, "$1")
	text = mdItalicUnd.ReplaceAllString(text, "$1")
	return text
}

// PlainHTML strips HTML tags and decodes the common entities, leaving the
// readable text of a fragment.
func PlainHTML(src string) string {
	return strings.TrimSpace(htmlEntities.Replace(htmlTag.ReplaceAllString(src, " ")))
}

// Markdown renders a Markdown source document as themed elements. It is a
// deliberately small renderer: headings, paragraphs, lists, quotes, fenced
// code, tables and rules, enough for the bundled sample documents.
func Markdown(w *gpui.Window, src string) gpui.Element {
	return component.Markdown(w, src)
}

// HTMLPreview renders a small HTML fragment as themed text. Paragraph-level
// tags select the element style; all other markup is stripped. It is the
// preview pane of the html and webview examples, not a full browser.
func HTMLPreview(w *gpui.Window, src string) gpui.Element {
	t := theme.Active(w)
	col := elements.NewDiv().FlexCol().Gap_3().W_Full().P_4()

	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	inPre := false
	var pre []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "<pre") {
			inPre = true
			continue
		}
		if inPre {
			if strings.HasPrefix(lower, "</pre") {
				block := component.NewCodeBlock(strings.Join(pre, "\n"))
				col.Child(block)
				pre = nil
				inPre = false
				continue
			}
			pre = append(pre, line)
			continue
		}
		if trimmed == "" {
			continue
		}
		text := PlainHTML(trimmed)
		if text == "" {
			continue
		}
		switch {
		case strings.HasPrefix(lower, "<h1"):
			col.Child(component.NewLabel(text).SemiBold().Size(component.SizeXl))
		case strings.HasPrefix(lower, "<h2"):
			col.Child(component.NewLabel(text).SemiBold().Size(component.SizeLg))
		case strings.HasPrefix(lower, "<h3") || strings.HasPrefix(lower, "<h4"):
			col.Child(component.NewLabel(text).SemiBold())
		case strings.HasPrefix(lower, "<li"):
			col.Child(elements.NewDiv().Flex().Gap_2().W_Full().
				Child(component.NewLabel("•").Muted()).
				Child(component.NewLabel(text)))
		case strings.HasPrefix(lower, "<blockquote"):
			quote := elements.NewDiv().P_2().W_Full().
				Child(component.NewLabel(text).Muted())
			quote.StyleRef().BorderL(Px(3))
			quote.StyleRef().SetBorderColor(t.Border)
			col.Child(quote)
		default:
			col.Child(component.NewLabel(text))
		}
	}
	if inPre {
		col.Child(component.NewCodeBlock(strings.Join(pre, "\n")))
	}
	return col
}
