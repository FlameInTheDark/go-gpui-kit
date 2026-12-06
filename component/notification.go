package component

import (
	"time"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/font"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/style"
)

// Notification is a toast notification model (the kit notification): title,
// message, semantic variant icon, optional action and close button, plus an
// optional auto-dismiss duration. Notifications are rendered by a
// Notifications stack.
type Notification struct {
	title       string
	message     string
	variant     AlertVariant
	icon        string
	durationMS  int64
	autohide    bool
	startedMS   int64
	expiryArmed bool
	closed      bool
	hovered     bool
	onClick     func(w *gpui.Window)
	onClose     func(w *gpui.Window)
	actionLabel string
	onAction    func(w *gpui.Window)
}

// ovlTitleBarHeight is the height of the custom title bar; top-anchored
// overlays leave room for it (the kit TITLE_BAR_HEIGHT).
const ovlTitleBarHeight = 34

// NewNotification creates a notification with the given title. It auto-hides
// after 5 seconds unless a duration is set.
func NewNotification(title string) *Notification {
	return &Notification{title: title, autohide: true, durationMS: 5000}
}

// NewInfoNotification creates a message-only info toast.
func NewInfoNotification(message string) *Notification {
	return &Notification{message: message, variant: AlertInfo, autohide: true, durationMS: 5000}
}

// NewSuccessNotification creates a message-only success toast.
func NewSuccessNotification(message string) *Notification {
	return &Notification{message: message, variant: AlertSuccess, autohide: true, durationMS: 5000}
}

// NewWarningNotification creates a message-only warning toast.
func NewWarningNotification(message string) *Notification {
	return &Notification{message: message, variant: AlertWarning, autohide: true, durationMS: 5000}
}

// NewErrorNotification creates a message-only error toast.
func NewErrorNotification(message string) *Notification {
	return &Notification{message: message, variant: AlertError, autohide: true, durationMS: 5000}
}

// Message sets the muted body text under the title.
func (n *Notification) Message(s string) *Notification { n.message = s; return n }

// Variant switches the semantic variant (default AlertDefault).
func (n *Notification) Variant(v AlertVariant) *Notification { n.variant = v; return n }

// Icon overrides the variant's default lucide icon name.
func (n *Notification) Icon(name string) *Notification { n.icon = name; return n }

// Duration sets the auto-dismiss time in ms (0 keeps the toast sticky).
func (n *Notification) Duration(ms int64) *Notification { n.durationMS = ms; return n }

// Autohide controls whether Duration is honored (default true).
func (n *Notification) Autohide(v bool) *Notification { n.autohide = v; return n }

// OnClick registers the handler fired when the toast body is clicked.
func (n *Notification) OnClick(f func(w *gpui.Window)) *Notification { n.onClick = f; return n }

// OnClose registers the handler fired when the toast is dismissed by the
// user or by expiry.
func (n *Notification) OnClose(f func(w *gpui.Window)) *Notification { n.onClose = f; return n }

// Action adds an inline action button with the given label and handler.
// Adding an action disables auto-hide so the user has time to use it.
func (n *Notification) Action(label string, f func(w *gpui.Window)) *Notification {
	n.actionLabel = label
	n.onAction = f
	n.autohide = false
	return n
}

// Closed reports whether the notification was dismissed (by the user or by
// expiry) and is no longer part of the stack.
func (n *Notification) Closed() bool { return n.closed }

// dismiss marks the notification closed.
func (n *Notification) dismiss() { n.closed = true }

// Notifications is a stack container for toasts (the kit
// notification-list): an Element that renders its open notifications as a
// top-right vertical column. Notifications with a Duration are removed
// automatically once the time elapses.
type Notifications struct {
	items     []*Notification
	placement string
	maxItems  int
	onExpiry  func(n *Notification, w *gpui.Window)

	root *elements.Div
}

// NewNotifications creates an empty toast stack.
func NewNotifications() *Notifications {
	return &Notifications{placement: "top-right", maxItems: 10}
}

// MaxItems caps the visible stack (default 10); adding
// beyond the cap drops the oldest notification.
func (ns *Notifications) MaxItems(n int) *Notifications {
	if n < 0 {
		n = 0
	}
	ns.maxItems = n
	return ns
}

// Placement sets the stack anchor: "top-right" (default), "top-left",
// "bottom-right", "bottom-left", "top-center" or "bottom-center".
func (ns *Notifications) Placement(p string) *Notifications {
	switch p {
	case "top-left", "bottom-right", "bottom-left", "top-center", "bottom-center", "top-right":
		ns.placement = p
	}
	return ns
}

// Clear removes every notification.
func (ns *Notifications) Clear() { ns.items = nil }

// Add appends a notification to the stack, pruning the oldest entries past
// the configured maximum.
func (ns *Notifications) Add(n *Notification) {
	ns.items = append(ns.items, n)
	if ns.maxItems > 0 && len(ns.items) > ns.maxItems {
		ns.items = ns.items[len(ns.items)-ns.maxItems:]
	}
}

// Remove drops the given notification from the stack.
func (ns *Notifications) Remove(n *Notification) {
	kept := ns.items[:0]
	for _, it := range ns.items {
		if it != n {
			kept = append(kept, it)
		}
	}
	ns.items = kept
}

// Count returns the number of notifications currently held.
func (ns *Notifications) Count() int { return len(ns.items) }

// OnExpiry registers the handler fired when a notification auto-dismisses.
func (ns *Notifications) OnExpiry(f func(n *Notification, w *gpui.Window)) {
	ns.onExpiry = f
}

// ElementID implements gpui.Element.
func (ns *Notifications) ElementID() gpui.ElementId {
	if ns.root == nil {
		return gpui.ElementId{}
	}
	return ns.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (ns *Notifications) RequestLayout(w *gpui.Window) {
	ns.processExpiry(w)
	ns.root = mountRoot(ns.build(w), w)
}

// Prepaint implements gpui.Element.
func (ns *Notifications) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(ns.root, w, bounds)
}

// Paint implements gpui.Element.
func (ns *Notifications) Paint(w *gpui.Window) { ns.root.Paint(w) }

// processExpiry retires notifications whose duration has elapsed. The state
// advances on frames; a one-shot timer requests the frame in interactive
// hosts so sticky-free toasts disappear while the app is idle.
func (ns *Notifications) processExpiry(w *gpui.Window) {
	if len(ns.items) == 0 {
		return
	}
	now := w.NowMilliseconds()
	kept := make([]*Notification, 0, len(ns.items))
	for _, n := range ns.items {
		if n.closed {
			continue
		}
		if n.durationMS > 0 && n.autohide {
			if n.startedMS == 0 {
				n.startedMS = now
				if !n.expiryArmed && w.CanScheduleTimers() {
					n.expiryArmed = true
					ovlScheduleRefresh(w, time.Duration(n.durationMS)*time.Millisecond)
				}
			}
			if now-n.startedMS >= n.durationMS {
				n.dismiss()
				if ns.onExpiry != nil {
					ns.onExpiry(n, w)
				}
				continue
			}
		}
		kept = append(kept, n)
	}
	ns.items = kept
}

func (ns *Notifications) build(w *gpui.Window) *elements.Div {
	root := elements.NewDiv()
	root.ID(idFor("notifications", nil))
	if len(ns.items) == 0 {
		return root
	}
	stack := elements.NewDiv()
	stack.ID(idFor("notifications-stack", nil))
	sst := stack.StyleRef()
	sst.Absolute()
	sst.FlexCol()
	sst.SetGap(def(8))
	const margin = float32(16)
	topMargin := margin + ovlTitleBarHeight
	switch ns.placement {
	case "top-left":
		sst.Top(px(topMargin))
		sst.Left(px(margin))
	case "bottom-left":
		sst.Bottom(px(margin))
		sst.Left(px(margin))
	case "bottom-right":
		sst.Bottom(px(margin))
		sst.Right(px(margin))
	case "top-center":
		sst.Top(px(topMargin))
		sst.Left(px(0))
		sst.Right(px(0))
		sst.ItemsCenter()
	case "bottom-center":
		sst.Bottom(px(margin))
		sst.Left(px(0))
		sst.Right(px(0))
		sst.ItemsCenter()
	default:
		sst.Top(px(topMargin))
		sst.Right(px(margin))
	}
	for _, n := range ns.items {
		stack.Child(ns.card(w, n))
	}
	// The stack is anchored to the viewport and paints above the rest of
	// the tree, even when the Notifications element sits inside a flex
	// column with no positioned ancestor.
	layer := elements.NewDiv().Size_Full()
	layer.Child(stack)
	root.Child(fullWindowOverlay(w, layer))
	return root
}

// card builds one toast surface.
func (ns *Notifications) card(w *gpui.Window, n *Notification) *elements.Div {
	t := themed(w)
	accent := alertAccent(w, n.variant)
	card := elements.NewDiv()
	card.ID(idFor("notification", n.title))
	cst := card.StyleRef()
	ovlApplySurface(w, card)
	cst.ShadowMd()
	cst.Flex()
	cst.ItemsStart()
	cst.SetGap(def(12))
	cst.W(px(382))
	cst.Px(def(16))
	cst.Py(def(14))
	cst.Rounded(abs(t.RadiusLg))
	cst.TextColor(t.PopoverForeground)
	card.OnHover(func(hovered bool, w *gpui.Window) {
		if n.hovered != hovered {
			n.hovered = hovered
			w.Refresh()
		}
	})
	card.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
		if ev.Button == platform.ButtonMiddle {
			n.dismiss()
			ns.Remove(n)
			if n.onClose != nil {
				n.onClose(w)
			}
			w.Refresh()
			w.StopPropagation()
		}
	})

	iconName := n.icon
	if iconName == "" {
		iconName = alertDefaultIcon(n.variant)
	}
	card.Child(icons.Svg(iconName, 16, accent))

	body := elements.NewDiv()
	bst := body.StyleRef()
	bst.FlexCol()
	bst.Flex1()
	bst.SetGap(def(2))
	if n.title != "" {
		titleBox := elements.NewDiv()
		tSt := titleBox.StyleRef()
		tSt.TextColor(t.PopoverForeground)
		tSt.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
		tSt.FontWeight(font.FontWeight(600))
		titleBox.Child(elements.NewText(n.title))
		body.Child(titleBox)
	}
	if n.message != "" {
		body.Child(labelText(n.message, t.MutedForeground, t.FontSizeSm))
	}
	if n.actionLabel != "" {
		action := elements.NewDiv()
		ast := action.StyleRef()
		ast.Flex()
		ast.TextColor(t.PrimaryBackground)
		ast.TextSize(geometry.PixelsLength(geometry.Px(t.FontSizeSm)))
		ast.CursorPointer()
		action.Hover(func(h *style.StyleRefinement) { h.TextColor(t.PrimaryHover) })
		action.Child(elements.NewText(n.actionLabel))
		if n.onAction != nil {
			action.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { n.onAction(w) })
		}
		body.Child(action)
	}
	card.Child(body)
	if n.onClick != nil {
		body.CursorPointer()
		body.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) { n.onClick(w) })
	}
	if n.hovered {
		close := ovlCloseIconButton(w, func(w *gpui.Window) {
			n.dismiss()
			ns.Remove(n)
			if n.onClose != nil {
				n.onClose(w)
			}
			w.Refresh()
		})
		close.StyleRef().SetSizeUniform(px(20))
		card.Child(close)
	}
	return card
}
