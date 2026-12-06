package component

import (
	"sync"
	"time"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
)

// clipboardCopiedUntil tracks the "Copied" transient state of ClipboardButton
// instances. ClipboardButton renders a plain element tree that the app
// rebuilds every frame, so the copied flag cannot live in the tree itself;
// it is keyed by the button's element id instead.
var clipboardCopiedUntil = struct {
	sync.Mutex
	until map[string]time.Time
}{until: map[string]time.Time{}}

// clipboardCopied reports whether the button with the given id is still in
// its transient "Copied" state.
func clipboardCopied(id string) bool {
	clipboardCopiedUntil.Lock()
	defer clipboardCopiedUntil.Unlock()
	until, ok := clipboardCopiedUntil.until[id]
	return ok && time.Now().Before(until)
}

// clipboardMarkCopied puts the button with the given id into the "Copied"
// state for roughly two seconds.
func clipboardMarkCopied(id string) {
	clipboardCopiedUntil.Lock()
	defer clipboardCopiedUntil.Unlock()
	clipboardCopiedUntil.until[id] = time.Now().Add(2 * time.Second)
}

// CopyToClipboard writes text to the system clipboard (the kit clipboard
// helpers).
//
// Platform wiring: go-gpui exposes the clipboard on the window's platform
// backend (platform.PlatformWindow.WriteClipboard). Every backend that
// implements PlatformWindow provides it — the headless backend stores the
// item in an in-memory clipboard, the native backends forward to the OS — so
// this helper works wherever a *gpui.Window is available. Reading the value
// back is a platform concern (platform.PlatformWindow.ReadClipboard) and is
// intentionally not wrapped here.
func CopyToClipboard(w *gpui.Window, text string) {
	if w == nil {
		return
	}
	pw := w.PlatformWindow()
	if pw == nil {
		return
	}
	pw.WriteClipboard(platform.ClipboardItem{Text: text})
}

// ClipboardButton renders a small ghost icon button that copies the text
// returned by getText to the clipboard (the kit Clipboard). After a copy
// the copy icon swaps to a check icon with a "Copied" label for about two
// seconds; the transient state is kept per button id in a package-level map
// because the rendered tree is rebuilt from scratch on every frame.
//
// getText runs at click time (it may read current component state through
// the window); onCopied, when non-nil, fires after the value was written.
// The copy itself goes through CopyToClipboard, i.e. the window's platform
// backend — see its doc comment for the platform wiring.
func ClipboardButton(label string, getText func(w *gpui.Window) string, onCopied func(w *gpui.Window)) *elements.Div {
	return clipboardButton(label, getText, func(_ string, w *gpui.Window) {
		if onCopied != nil {
			onCopied(w)
		}
	})
}

// ClipboardButtonValue is ClipboardButton whose copied handler receives the
// text that was written to the clipboard (the kit Clipboard.on_copied).
func ClipboardButtonValue(label string, getText func(w *gpui.Window) string, onCopied func(value string, w *gpui.Window)) *elements.Div {
	return clipboardButton(label, getText, onCopied)
}

func clipboardButton(label string, getText func(w *gpui.Window) string, onCopied func(value string, w *gpui.Window)) *elements.Div {
	id := idFor("clipboard-btn", label)
	key := id.String()
	copied := clipboardCopied(key)

	btn := NewButton("").Variant(ButtonGhost).Size(SizeXs).Tooltip(label)
	btn.Icon(string(icons.IconCopy))
	if copied {
		btn.Icon(string(icons.IconCheck))
	} else {
		btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			value := ""
			if getText != nil {
				value = getText(w)
				CopyToClipboard(w, value)
			}
			clipboardMarkCopied(key)
			ovlScheduleRefresh(w, 2*time.Second)
			if onCopied != nil {
				onCopied(value, w)
			}
			w.Refresh()
			w.StopPropagation()
		})
	}

	d := elements.NewDiv()
	d.ID(id)
	d.Child(btn)
	return d
}
