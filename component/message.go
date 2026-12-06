package component

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// defaultMessageWidth is the MaxWidth applied when MaxWidth was never set.
const defaultMessageWidth float32 = 560

// Message renders a rich message row (the kit message): an initials avatar,
// an author line with timestamp, the body text, reaction chips and a hover
// action row (kept always visible in this implementation).
type Message struct {
	text        string
	author      string
	avatarLabel string
	timestamp   string
	reactions   []string
	onReaction  func(emoji string, w *gpui.Window)
	edited      bool
	actions     []gpui.Element
	maxWidth    float32
	root        *elements.Div
}

// NewMessage creates a message row with the given body text.
func NewMessage(text string) *Message {
	return &Message{text: text, maxWidth: defaultMessageWidth}
}

// Author sets the sender name shown in the header line.
func (m *Message) Author(a string) *Message { m.author = a; return m }

// AvatarLabel sets the initials rendered in the avatar circle (defaults to
// the first letters of the author name).
func (m *Message) AvatarLabel(l string) *Message { m.avatarLabel = l; return m }

// Timestamp sets the timestamp shown after the author name.
func (m *Message) Timestamp(ts string) *Message { m.timestamp = ts; return m }

// Reactions sets the reaction chips. Each entry is an emoji optionally
// followed by a space and a count ("👍 3"); clicking a chip calls the
// OnReaction handler with the emoji part.
func (m *Message) Reactions(r []string) *Message { m.reactions = r; return m }

// OnReaction registers the handler fired when a reaction chip is clicked.
func (m *Message) OnReaction(f func(emoji string, w *gpui.Window)) *Message {
	m.onReaction = f
	return m
}

// Edited marks the message as edited: the body line gets an "(edited)"
// suffix.
func (m *Message) Edited() *Message { m.edited = true; return m }

// IsEdited reports whether the edited marker is shown.
func (m *Message) IsEdited() bool { return m.edited }

// Actions sets trailing action elements rendered in a small ghost row below
// the body (always visible in this implementation).
func (m *Message) Actions(a []gpui.Element) *Message { m.actions = a; return m }

// MaxWidth caps the message column width in logical pixels (default 560).
func (m *Message) MaxWidth(w float32) *Message {
	if w > 0 {
		m.maxWidth = w
	}
	return m
}

// ElementID implements gpui.Element.
func (m *Message) ElementID() gpui.ElementId {
	if m.root == nil {
		return gpui.ElementId{}
	}
	return m.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (m *Message) RequestLayout(w *gpui.Window) { m.root = mountRoot(m.build(w), w) }

// Prepaint implements gpui.Element.
func (m *Message) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(m.root, w, bounds)
}

// Paint implements gpui.Element.
func (m *Message) Paint(w *gpui.Window) { m.root.Paint(w) }

// initials derives the avatar initials from the author name.
func initials(name, fallback string) string {
	if fallback != "" {
		return fallback
	}
	fields := strings.Fields(name)
	if len(fields) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, f := range fields {
		if sb.Len() >= 2 {
			break
		}
		r := []rune(f)
		if len(r) == 0 {
			continue
		}
		sb.WriteRune(r[0])
	}
	if sb.Len() == 0 {
		return ""
	}
	return strings.ToUpper(sb.String())
}

// splitReaction splits a reaction entry into the emoji and its count; the
// count is empty when the entry carries none.
func splitReaction(r string) (emoji, count string) {
	if i := strings.IndexByte(r, ' '); i >= 0 {
		return r[:i], strings.TrimSpace(r[i+1:])
	}
	return r, ""
}

func (m *Message) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	row := elements.NewDiv()
	row.ID(idFor("message", m.author))
	st := row.StyleRef()
	st.Flex()
	st.ItemsStart()
	st.SetGap(def(8))
	st.MinW_0()
	st.W_Full()

	// Avatar: initials chip rendered inline (no avatar dependency).
	label := initials(m.author, m.avatarLabel)
	avatar := elements.NewDiv()
	as := avatar.StyleRef()
	as.Flex()
	as.ItemsCenter()
	as.JustifyCenter()
	as.FlexNone()
	avatar.Size(px(28), px(28))
	as.Rounded(abs(14))
	as.BgColor(t.MutedBackground)
	as.TextColor(t.Foreground)
	as.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeXs)))
	if label != "" {
		avatar.Child(elements.NewText(label))
	}
	row.Child(avatar)

	// Content column.
	col := elements.NewDiv()
	cs := col.StyleRef()
	cs.FlexCol()
	cs.MinW_0()
	cs.MaxW(px(m.maxWidth))
	cs.SetGap(def(4))
	row.Child(col)

	// Author line: name (semibold) + timestamp (+ edited marker).
	if m.author != "" || m.timestamp != "" || m.edited {
		head := elements.NewDiv()
		hs := head.StyleRef()
		hs.Flex()
		hs.ItemsBaseline()
		hs.SetGap(def(6))
		if m.author != "" {
			name := elements.NewDiv()
			ns := name.StyleRef()
			ns.TextColor(t.Foreground)
			ns.FontWeight(font.FontWeight(fontWeightSemibold))
			head.Child(name.Child(elements.NewText(m.author)))
		}
		if m.timestamp != "" {
			time := elements.NewDiv()
			ts := time.StyleRef()
			ts.TextColor(t.MutedForeground)
			ts.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeXs)))
			head.Child(time.Child(elements.NewText(m.timestamp)))
		}
		if m.edited {
			edited := elements.NewDiv()
			es := edited.StyleRef()
			es.TextColor(t.MutedForeground)
			es.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeXs)))
			head.Child(edited.Child(elements.NewText("(edited)")))
		}
		col.Child(head)
	}

	// Body text.
	body := elements.NewDiv()
	bs := body.StyleRef()
	bs.TextColor(t.Foreground)
	bs.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
	bs.LineHeight(def(20))
	body.Child(elements.NewText(m.text))
	col.Child(body)

	// Reactions row: MutedBackground pills with emoji + optional count.
	if len(m.reactions) > 0 {
		reacts := elements.NewDiv()
		rs := reacts.StyleRef()
		rs.Flex()
		rs.ItemsCenter()
		reacts.FlexWrap()
		rs.SetGap(def(4))
		for _, r := range m.reactions {
			emoji, count := splitReaction(r)
			chip := elements.NewDiv()
			chip.ID(idFor("reaction", emoji))
			chs := chip.StyleRef()
			chs.Flex()
			chs.ItemsCenter()
			chs.SetGap(def(3))
			chs.BgColor(t.MutedBackground)
			chs.SetBorderColor(t.Border)
			chs.Border(abs(1))
			chs.Rounded(abs(t.RadiusLg))
			chs.Px(def(7))
			chs.Py(def(2))
			chs.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeXs)))
			chs.CursorPointer()
			chip.Hover(func(h *style.StyleRefinement) {
				h.BgColor(t.SecondaryBackground)
			})
			chip.Child(elements.NewText(emoji))
			if count != "" {
				cn := elements.NewDiv()
				cns := cn.StyleRef()
				cns.TextColor(t.MutedForeground)
				chip.Child(cn.Child(elements.NewText(count)))
			}
			emojiHit := emoji
			if m.onReaction != nil {
				chip.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
					m.onReaction(emojiHit, w)
				})
			}
			reacts.Child(chip)
		}
		col.Child(reacts)
	}

	// Actions row: small ghost row under the body (always visible here).
	if len(m.actions) > 0 {
		actions := elements.NewDiv()
		acs := actions.StyleRef()
		acs.Flex()
		acs.ItemsCenter()
		acs.SetGap(def(2))
		for _, a := range m.actions {
			if a == nil {
				continue
			}
			actions.Child(a)
		}
		col.Child(actions)
	}

	return row
}
