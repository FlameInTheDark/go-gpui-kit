package component

import (
	"fmt"
	"strings"

	"github.com/FlameInTheDark/go-gpui-kit/icons"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/style"
)

// attachmentChipWidth is the chip width while an upload progress bar shows
// (the bar needs a definite width to fill by percentage).
const attachmentChipWidth float32 = 240

// AttachmentStatus is the upload lifecycle state of an Attachment.
type AttachmentStatus int

// Attachment statuses.
const (
	// AttachmentPending is queued and has not started uploading.
	AttachmentPending AttachmentStatus = iota
	// AttachmentUploading is transferring bytes.
	AttachmentUploading
	// AttachmentProcessing is being processed by the server.
	AttachmentProcessing
	// AttachmentComplete finished successfully.
	AttachmentComplete
	// AttachmentFailed failed and can be retried.
	AttachmentFailed
)

// InProgress reports whether the status is pending, uploading or processing.
func (s AttachmentStatus) InProgress() bool {
	return s == AttachmentPending || s == AttachmentUploading || s == AttachmentProcessing
}

// Attachment renders a file chip (the kit attachment): a type icon, the
// truncated file name, the size label, an optional upload progress bar and a
// remove button. Clicking the chip fires OnOpen.
type Attachment struct {
	name      string
	fileType  string
	size      string
	onRemove  func(w *gpui.Window)
	onOpen    func(w *gpui.Window)
	onRetry   func(w *gpui.Window)
	uploading bool
	progress  float32
	status    AttachmentStatus
	hasStatus bool

	root *elements.Div
}

// NewAttachment creates a file chip for the given file name.
func NewAttachment(name string) *Attachment {
	return &Attachment{name: name}
}

// FileType sets the file kind used for the icon ("pdf", "image", a file
// extension, ...). When empty the kind derives from the name extension.
func (a *Attachment) FileType(kind string) *Attachment { a.fileType = kind; return a }

// Size sets the display size label (e.g. "2.4 MB").
func (a *Attachment) Size(size string) *Attachment { a.size = size; return a }

// OnRemove registers the remove (X) button handler.
func (a *Attachment) OnRemove(f func(w *gpui.Window)) *Attachment { a.onRemove = f; return a }

// OnOpen registers the chip activation handler.
func (a *Attachment) OnOpen(f func(w *gpui.Window)) *Attachment { a.onOpen = f; return a }

// OnRetry registers the retry button handler shown in the failed state.
func (a *Attachment) OnRetry(f func(w *gpui.Window)) *Attachment { a.onRetry = f; return a }

// Status sets the upload lifecycle state.
func (a *Attachment) Status(s AttachmentStatus) *Attachment {
	a.status = s
	a.hasStatus = true
	a.uploading = s == AttachmentUploading
	return a
}

// Uploading shows the inline upload progress bar at the given fraction
// (0..1).
func (a *Attachment) Uploading(fraction float32) *Attachment {
	a.uploading = true
	a.progress = clampUnit(fraction)
	if !a.hasStatus {
		a.status = AttachmentUploading
	}
	return a
}

// Progress sets the upload fraction and marks the attachment uploading.
func (a *Attachment) Progress(fraction float32) *Attachment { return a.Uploading(fraction) }

// effectiveStatus resolves the lifecycle state, defaulting to complete for a
// plain attachment and uploading while a fraction is displayed.
func (a *Attachment) effectiveStatus() AttachmentStatus {
	if a.hasStatus {
		return a.status
	}
	if a.uploading {
		return AttachmentUploading
	}
	return AttachmentComplete
}

// ElementID implements gpui.Element.
func (a *Attachment) ElementID() gpui.ElementId {
	if a.root == nil {
		return gpui.ElementId{}
	}
	return a.root.ElementID()
}

// RequestLayout implements gpui.Element.
func (a *Attachment) RequestLayout(w *gpui.Window) { a.root = mountRoot(a.build(w), w) }

// Prepaint implements gpui.Element.
func (a *Attachment) Prepaint(w *gpui.Window, bounds geometry.Bounds[geometry.Pixels]) {
	prepaintRoot(a.root, w, bounds)
}

// Paint implements gpui.Element.
func (a *Attachment) Paint(w *gpui.Window) { a.root.Paint(w) }

// iconFor resolves the file icon: pdf/text kinds use the text-file icon,
// image kinds the image icon, everything else the generic file icon.
func (a *Attachment) iconFor() icons.IconName {
	kind := a.fileType
	if kind == "" {
		if idx := strings.LastIndex(a.name, "."); idx >= 0 {
			kind = strings.ToLower(a.name[idx+1:])
		}
	}
	switch kind {
	case "pdf", "txt", "md", "doc", "docx", "rtf", "text", "document":
		return icons.IconFileText
	case "png", "jpg", "jpeg", "gif", "webp", "bmp", "svg", "image":
		return icons.IconImage
	default:
		return icons.IconFile
	}
}

func (a *Attachment) build(w *gpui.Window) *elements.Div {
	t := themed(w)
	status := a.effectiveStatus()
	d := elements.NewDiv()
	d.ID(idFor("attachment", a.name))
	st := d.StyleRef()
	st.BgColor(t.MutedBackground)
	st.Rounded_Md()
	st.Px(def(10))
	st.Py(def(6))
	// The chip needs a definite width: the inner row is a flex line whose name
	// cell flexes, and a flex item with a percentage basis inside an
	// auto-width row collapses to zero, wrapping the file name one character
	// per line (the chip then grew to the height of that vertical column).
	st.W(px(attachmentChipWidth))
	if status == AttachmentUploading {
		st.FlexCol()
		st.SetGap(def(6))
	} else {
		st.Flex()
		st.ItemsCenter()
	}
	if a.onOpen != nil && !a.uploading {
		st.CursorPointer()
		d.Hover(func(h *style.StyleRefinement) {
			h.BgColor(t.Border)
		})
		d.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			if a.onOpen != nil {
				a.onOpen(w)
			}
		})
	}

	row := elements.NewDiv()
	row.ID(idFor("attachment-row", a.name))
	rst := row.StyleRef()
	rst.Flex()
	rst.ItemsCenter()
	rst.W_Full()
	rst.SetGap(def(8))
	iconColor := t.MutedForeground
	nameColor := t.Foreground
	if status == AttachmentFailed {
		iconColor = t.DangerBackground
		nameColor = t.DangerBackground
	}
	row.Child(icons.Svg(a.iconFor(), 16, iconColor))

	name := elements.NewDiv()
	name.ID(idFor("attachment-name", a.name))
	nst := name.StyleRef()
	nst.Flex1()
	nst.OverflowHidden()
	nst.MaxW(px(180))
	nst.TextColor(nameColor)
	nst.TextSize(abs(t.FontSizeSm))
	nameText := elements.NewText(a.name)
	name.Child(nameText)
	row.Child(name)

	if status == AttachmentUploading {
		percent := labelText(fmt.Sprintf("%d%%", int(a.progress*100+0.5)), t.MutedForeground, t.FontSizeXs)
		row.Child(percent)
	} else if a.size != "" {
		row.Child(labelText(a.size, t.MutedForeground, t.FontSizeXs))
	}

	switch status {
	case AttachmentProcessing:
		row.Child(iconOf(w, icons.IconLoader, 12, t.MutedForeground))
	case AttachmentFailed:
		row.Child(iconOf(w, icons.IconTriangleAlert, 12, t.DangerBackground))
	case AttachmentComplete:
		if a.hasStatus {
			row.Child(iconOf(w, icons.IconCircleCheck, 12, t.SuccessBackground))
		}
	}

	if status == AttachmentFailed && a.onRetry != nil {
		row.Child(a.retryButton(w))
	}
	if a.onRemove != nil {
		row.Child(a.removeButton(w))
	}
	d.Child(row)

	if status == AttachmentUploading {
		d.Child(a.progressTrack(w))
	}
	return d
}

// retryButton renders the retry (refresh) action for a failed upload.
func (a *Attachment) retryButton(w *gpui.Window) *elements.Div {
	t := themed(w)
	btn := elements.NewDiv()
	btn.ID(idFor("attachment-retry", a.name))
	bst := btn.StyleRef()
	bst.Flex()
	bst.ItemsCenter()
	bst.JustifyCenter()
	bst.W(px(20))
	bst.H(px(20))
	bst.Rounded(abs(4))
	bst.CursorPointer()
	btn.Hover(func(h *style.StyleRefinement) {
		h.BgColor(t.Border)
	})
	btn.Child(icons.Svg(icons.IconRefreshCw, 14, t.DangerBackground))
	btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		w.StopPropagation()
		if a.onRetry != nil {
			a.onRetry(w)
		}
	})
	return btn
}

// removeButton renders the X button; its click stops propagation so the
// chip's OnOpen handler does not fire.
func (a *Attachment) removeButton(w *gpui.Window) *elements.Div {
	t := themed(w)
	btn := elements.NewDiv()
	btn.ID(idFor("attachment-remove", a.name))
	bst := btn.StyleRef()
	bst.Flex()
	bst.ItemsCenter()
	bst.JustifyCenter()
	bst.W(px(20))
	bst.H(px(20))
	bst.Rounded(abs(4))
	bst.CursorPointer()
	btn.Hover(func(h *style.StyleRefinement) {
		h.BgColor(t.Border)
	})
	btn.Child(icons.Svg(icons.IconX, 14, t.MutedForeground))
	btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
		w.StopPropagation()
		if a.onRemove != nil {
			a.onRemove(w)
		}
	})
	return btn
}

// progressTrack renders the inline upload bar: a full-width track with a
// themed fill sized by the progress fraction.
func (a *Attachment) progressTrack(w *gpui.Window) *elements.Div {
	t := themed(w)
	const chipPadding float32 = 10
	trackW := attachmentChipWidth - 2*chipPadding
	track := elements.NewDiv()
	track.ID(idFor("attachment-progress", a.name))
	tst := track.StyleRef()
	tst.W_Full()
	tst.H(px(4))
	tst.Rounded_Full()
	tst.BgColor(t.ProgressBarBackground)
	tst.OverflowHidden()
	fill := elements.NewDiv()
	fill.ID(idFor("attachment-progress-fill", a.name))
	fst := fill.StyleRef()
	fst.W(px(trackW * a.progress))
	fst.H_Full()
	fst.Rounded_Full()
	fst.BgColor(t.PrimaryBackground)
	track.Child(fill)
	return track
}
