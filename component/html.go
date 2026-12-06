package component

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"golang.org/x/net/html"
)

// HTML renders an HTML document or fragment as themed elements: headings,
// paragraphs with styled inline runs (emphasis, code, links), lists,
// blockquotes, preformatted code, rules, tables and images. It is a
// readable-text renderer, not a browser engine: CSS is ignored, scripts
// never run, and form controls render as their text.
func HTML(w *gpui.Window, src string) gpui.Element {
	return htmlRender(w, src, htmlOptions{scale: 1})
}

// htmlRenderThemed is htmlRender with an explicit theme (the WebView
// fallback renders pages with its SetTheme palette choice).
func htmlRenderThemed(w *gpui.Window, src string, opts htmlOptions, t *theme.Theme) gpui.Element {
	return htmlRenderTheme(w, src, opts, t)
}

func htmlRender(w *gpui.Window, src string, opts htmlOptions) gpui.Element {
	return htmlRenderTheme(w, src, opts, themed(w))
}

// HTMLTitle extracts the document title text of an HTML source, or "".
func HTMLTitle(src string) string {
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return ""
	}
	var title string
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if title != "" {
			return
		}
		if n.Type == html.ElementNode && n.Data == "title" {
			title = strings.TrimSpace(htmlTextContent(n))
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return title
}

type htmlOptions struct {
	base           string
	onLink         func(url string)
	onLinkRegister func(url string, el *elements.Div)
	imageFor       func(url, alt string, widthAttr int) gpui.Element
	scale          float32
}

type htmlSeg struct {
	text      string
	href      string // resolved absolute URL ("" = not a link)
	bold      bool
	italic    bool
	code      bool
	strike    bool
	underline bool
	br        bool
	img       string // resolved absolute image URL (isImg)
	alt       string
	imgW      int
	isImg     bool
}

func htmlRenderTheme(w *gpui.Window, src string, opts htmlOptions, t *theme.Theme) gpui.Element {
	if t == nil {
		t = themed(w)
	}
	if opts.scale <= 0 {
		opts.scale = 1
	}
	root := elements.NewDiv()
	root.ID(idFor("html", 0))
	st := root.StyleRef()
	st.FlexCol()
	st.SetGap(def(12 * opts.scale))
	st.W_Full()
	st.TextColor(t.Foreground)
	st.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeBase * opts.scale)))

	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		root.Child(NewLabel(strings.TrimSpace(src)))
		return root
	}
	body := findBody(doc)
	if body == nil {
		body = doc
	}
	for _, el := range htmlBlocks(w, t, body, opts, htmlSeg{}) {
		root.Child(el)
	}
	return root
}

func findBody(n *html.Node) *html.Node {
	if n.Type == html.ElementNode && n.Data == "body" {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if b := findBody(c); b != nil {
			return b
		}
	}
	return nil
}

func htmlTextContent(n *html.Node) string {
	var sb strings.Builder
	var walk func(x *html.Node)
	walk = func(x *html.Node) {
		if x.Type == html.TextNode {
			sb.WriteString(x.Data)
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return sb.String()
}

func htmlAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func resolveWebURL(base, href string) (string, bool) {
	href = strings.TrimSpace(href)
	if href == "" {
		return "", false
	}
	u, err := url.Parse(href)
	if err != nil {
		return "", false
	}
	if base != "" {
		if bu, berr := url.Parse(base); berr == nil {
			u = bu.ResolveReference(u)
		}
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", false
	}
	if u.Host == "" {
		return "", false
	}
	return u.String(), true
}

// htmlBlocks renders the block-level children of n.
func htmlBlocks(w *gpui.Window, t *theme.Theme, n *html.Node, opts htmlOptions, style htmlSeg) []gpui.Element {
	var out []gpui.Element
	var inline []htmlSeg
	flush := func() {
		if len(inline) > 0 {
			out = append(out, htmlPara(w, t, inline, opts, 0, 0))
			inline = nil
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			inline = append(inline, htmlSeg{text: c.Data})
			continue
		}
		if c.Type != html.ElementNode {
			continue
		}
		switch c.Data {
		case "script", "style", "head", "title", "meta", "link", "noscript", "template", "svg", "math", "iframe", "object", "embed", "input", "select", "textarea", "button":
			// Not rendered (button keeps its text via the inline path below
			// when it appears inside a paragraph; at block level skip).
			if c.Data == "button" {
				inline = append(inline, htmlSeg{text: strings.TrimSpace(htmlTextContent(c))})
			}
			continue
		case "h1", "h2", "h3", "h4", "h5", "h6":
			flush()
			size, weight := htmlHeadingStyle(t, c.Data, opts.scale)
			var segs []htmlSeg
			htmlCollectInline(c, style, opts, &segs)
			out = append(out, htmlPara(w, t, segs, opts, size, weight))
		case "p":
			flush()
			var segs []htmlSeg
			htmlCollectInline(c, style, opts, &segs)
			out = append(out, htmlPara(w, t, segs, opts, 0, 0))
		case "ul", "ol":
			flush()
			out = append(out, htmlList(w, t, c, opts, c.Data == "ol"))
		case "li":
			flush()
			out = append(out, htmlListItem(w, t, c, opts, "•"))
		case "blockquote":
			flush()
			q := elements.NewDiv()
			qst := q.StyleRef()
			qst.FlexCol()
			qst.Gap_2()
			qst.P_2()
			qst.W_Full()
			qst.BorderL(abs(3))
			qst.SetBorderColor(t.Border)
			qst.TextColor(t.MutedForeground)
			for _, el := range htmlBlocks(w, t, c, opts, style) {
				q.Child(el)
			}
			out = append(out, q)
		case "pre":
			flush()
			out = append(out, NewCodeBlock(strings.TrimSuffix(htmlTextContent(c), "\n")))
		case "hr":
			flush()
			rule := elements.NewDiv().W_Full().H(px(1))
			rule.StyleRef().BgColor(t.Border)
			out = append(out, rule)
		case "table":
			flush()
			if rows := htmlTableRows(c); len(rows) > 0 {
				out = append(out, markdownTable(rows))
			}
		case "div", "section", "article", "main", "header", "footer", "nav", "aside", "figure", "figcaption", "form", "fieldset", "address", "details", "summary", "body", "html", "center":
			flush()
			out = append(out, htmlBlocks(w, t, c, opts, style)...)
		default:
			// Inline-level element at block level: gather into the
			// current paragraph.
			htmlCollectInline(c, style, opts, &inline)
		}
	}
	flush()
	return out
}

func htmlHeadingStyle(t *theme.Theme, tag string, scale float32) (float32, int) {
	switch tag {
	case "h1":
		return t.FontSizeXl * scale, 600
	case "h2":
		return t.FontSizeLg * scale, 600
	case "h3":
		return t.FontSizeBase * scale, 600
	default:
		return t.FontSizeSm * scale, 600
	}
}

func htmlList(w *gpui.Window, t *theme.Theme, n *html.Node, opts htmlOptions, ordered bool) gpui.Element {
	list := elements.NewDiv()
	list.StyleRef().FlexCol()
	list.StyleRef().SetGap(def(4))
	list.StyleRef().W_Full()
	ix := 0
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || c.Data != "li" {
			continue
		}
		ix++
		marker := "•"
		if ordered {
			marker = itoa(ix) + "."
		}
		list.Child(htmlListItem(w, t, c, opts, marker))
	}
	return list
}

func htmlListItem(w *gpui.Window, t *theme.Theme, li *html.Node, opts htmlOptions, marker string) gpui.Element {
	row := elements.NewDiv()
	row.StyleRef().Flex()
	row.StyleRef().Gap_2()
	row.StyleRef().W_Full()
	mw := elements.NewDiv()
	mw.StyleRef().FlexNone()
	mw.Child(NewLabel(marker).Muted())
	row.Child(mw)
	content := elements.NewDiv()
	content.StyleRef().FlexCol()
	content.StyleRef().Flex1()
	content.StyleRef().MinW_0()
	content.StyleRef().Gap_2()
	for _, el := range htmlBlocks(w, t, li, opts, htmlSeg{}) {
		if para, ok := el.(*elements.Div); ok && para != nil {
			content.Child(para)
		} else {
			content.Child(el)
		}
	}
	row.Child(content)
	return row
}

func htmlTableRows(table *html.Node) [][]string {
	var rows [][]string
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			var cells []string
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && (c.Data == "td" || c.Data == "th") {
					cells = append(cells, strings.Join(strings.Fields(htmlTextContent(c)), " "))
				}
			}
			if len(cells) > 0 {
				rows = append(rows, cells)
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(table)
	return rows
}

// htmlCollectInline gathers inline segments from a node's children with
// inherited style flags from a/strong/em/code/u/s ancestors.
func htmlCollectInline(n *html.Node, style htmlSeg, opts htmlOptions, out *[]htmlSeg) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			*out = append(*out, htmlSeg{text: c.Data, bold: style.bold, italic: style.italic, code: style.code, strike: style.strike, underline: style.underline, href: style.href})
			continue
		}
		if c.Type != html.ElementNode {
			continue
		}
		st := style
		switch c.Data {
		case "script", "style", "noscript", "template", "svg", "math", "iframe", "input", "select", "textarea":
			continue
		case "a":
			if href, ok := resolveWebURL(opts.base, htmlAttr(c, "href")); ok {
				st.href = href
			}
			// Adjacent links in minified markup have no whitespace text
			// between them; separate links from surrounding inline
			// content with a space so nav rows stay readable (the
			// tokenizer collapses duplicate spaces).
			*out = append(*out, htmlSeg{text: " ", href: st.href})
			htmlCollectInline(c, st, opts, out)
			*out = append(*out, htmlSeg{text: " ", href: st.href})
		case "strong", "b":
			st.bold = true
			htmlCollectInline(c, st, opts, out)
		case "em", "i":
			st.italic = true
			htmlCollectInline(c, st, opts, out)
		case "code":
			st.code = true
			htmlCollectInline(c, st, opts, out)
		case "s", "strike", "del":
			st.strike = true
			htmlCollectInline(c, st, opts, out)
		case "u":
			st.underline = true
			htmlCollectInline(c, st, opts, out)
		case "br":
			*out = append(*out, htmlSeg{br: true})
		case "img":
			src := htmlAttr(c, "src")
			if resolved, ok := resolveWebURL(opts.base, src); ok {
				wAttr, _ := strconv.Atoi(htmlAttr(c, "width"))
				*out = append(*out, htmlSeg{isImg: true, img: resolved, alt: htmlAttr(c, "alt"), imgW: wAttr})
			}
		case "button":
			*out = append(*out, htmlSeg{text: strings.TrimSpace(htmlTextContent(c)), bold: style.bold, italic: style.italic, code: style.code, strike: style.strike, underline: style.underline, href: style.href})
		default:
			// Inline elements (span, font, small, sub, sup, ...) and any
			// stray block inside a paragraph: recurse with same style,
			// separating block boundaries with spaces.
			switch c.Data {
			case "p", "div", "li", "tr", "td", "th", "h1", "h2", "h3", "h4", "h5", "h6", "blockquote", "pre", "section", "article":
				*out = append(*out, htmlSeg{text: " "})
				htmlCollectInline(c, st, opts, out)
				*out = append(*out, htmlSeg{text: " "})
			default:
				htmlCollectInline(c, st, opts, out)
			}
		}
	}
}

type htmlToken struct {
	text string
	seg  htmlSeg
	br   bool
}

// htmlTokenize splits segments into word / space / break / image tokens.
func htmlTokenize(segs []htmlSeg) []htmlToken {
	var out []htmlToken
	for _, seg := range segs {
		if seg.br {
			out = append(out, htmlToken{seg: seg, br: true})
			continue
		}
		if seg.isImg {
			out = append(out, htmlToken{seg: seg})
			continue
		}
		var word strings.Builder
		flushWord := func() {
			if word.Len() > 0 {
				out = append(out, htmlToken{text: word.String(), seg: seg})
				word.Reset()
			}
		}
		for _, r := range seg.text {
			if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
				flushWord()
				// One normalized space token per whitespace run.
				if n := len(out); n == 0 || out[n-1].text != " " {
					out = append(out, htmlToken{text: " ", seg: seg})
				}
				continue
			}
			word.WriteRune(r)
		}
		flushWord()
	}
	// Trim leading/trailing space tokens (paragraph edges).
	for len(out) > 0 && out[0].text == " " {
		out = out[1:]
	}
	for len(out) > 0 && out[len(out)-1].text == " " {
		out = out[:len(out)-1]
	}
	return out
}

// htmlPara renders inline segments as a wrapped paragraph row. headingPx > 0
// applies a heading size/weight to the whole paragraph.
func htmlPara(w *gpui.Window, t *theme.Theme, segs []htmlSeg, opts htmlOptions, headingPx float32, weight int) gpui.Element {
	para := elements.NewDiv()
	pst := para.StyleRef()
	pst.Flex()
	pst.SetFlexWrap()
	pst.ItemsCenter()
	pst.W_Full()
	if headingPx > 0 {
		pst.TextSize(geometry.PixelsLength(geometry.Px(headingPx)))
		if weight > 0 {
			pst.FontWeight(font.FontWeight(weight))
		}
	}
	for _, tok := range htmlTokenize(segs) {
		switch {
		case tok.br:
			br := elements.NewDiv()
			br.StyleRef().W_Full()
			br.StyleRef().FlexNone()
			br.StyleRef().H(px(0))
			para.Child(br)
		case tok.seg.isImg:
			para.Child(htmlImageToken(w, t, tok.seg, opts))
		case tok.text == " ":
			sp := elements.NewDiv()
			sp.StyleRef().FlexNone()
			sp.Child(elements.NewText(" "))
			para.Child(sp)
		default:
			para.Child(htmlWordToken(w, t, tok, opts))
		}
	}
	return para
}

func htmlWordToken(w *gpui.Window, t *theme.Theme, tok htmlToken, opts htmlOptions) *elements.Div {
	seg := tok.seg
	div := elements.NewDiv()
	st := div.StyleRef()
	st.FlexNone()
	if seg.code {
		st.BgColor(t.MutedBackground)
		st.Rounded(abs(3))
		st.Px(def(3))
		st.FontFamily("monospace")
	}
	if seg.href != "" {
		st.TextColor(t.Link)
		st.Underline()
		st.CursorPointer()
	} else {
		st.TextColor(t.Foreground)
	}
	if seg.bold {
		st.FontWeight(font.FontWeight(700))
	}
	if seg.italic {
		st.Italic()
	}
	if seg.strike {
		st.LineThrough()
	}
	if seg.underline && seg.href == "" {
		st.Underline()
	}
	txt := elements.NewText(tok.text)
	if seg.href != "" {
		txt.WithTextColor(t.Link)
	}
	div.Child(txt)
	if seg.href != "" {
		href := seg.href
		if opts.onLinkRegister != nil {
			opts.onLinkRegister(href, div)
		}
		if opts.onLink != nil {
			div.OnClick(func(_ gpui.ClickEvent, win *gpui.Window) {
				opts.onLink(href)
			})
		}
	}
	return div
}

func htmlImageToken(w *gpui.Window, t *theme.Theme, seg htmlSeg, opts htmlOptions) gpui.Element {
	if opts.imageFor != nil {
		return opts.imageFor(seg.img, seg.alt, seg.imgW)
	}
	return htmlImagePlaceholder(t, seg.alt, seg.imgW)
}

func htmlImagePlaceholder(t *theme.Theme, alt string, widthAttr int) gpui.Element {
	width := float32(120)
	if widthAttr > 0 {
		width = float32(widthAttr)
	}
	box := elements.NewDiv()
	bst := box.StyleRef()
	bst.Flex()
	bst.ItemsCenter()
	bst.JustifyCenter()
	bst.W(px(width))
	bst.H(px(width * 0.5))
	bst.BgColor(t.MutedBackground)
	bst.SetBorderColor(t.Border)
	bst.Border(abs(1))
	bst.Rounded(abs(6))
	label := alt
	if label == "" {
		label = "image"
	}
	box.Child(labelText(label, t.MutedForeground, t.FontSizeXs))
	return box
}
