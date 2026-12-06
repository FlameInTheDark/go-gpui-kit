package component

import (
	"strings"

	"github.com/FlameInTheDark/go-gpui-kit/theme"
	"github.com/FlameInTheDark/go-gpui/elements"
	"github.com/FlameInTheDark/go-gpui/geometry"
	"github.com/FlameInTheDark/go-gpui/gpui"
	"github.com/FlameInTheDark/go-gpui/platform"
	"github.com/FlameInTheDark/go-gpui/text"
)

// Touch selection geometry, mirroring the upstream presentation: a 2px bar
// down the caret line with a 10px knob at its outer end (above the line for
// the start end, below it for the end end), a 44px-wide grab target, and an
// edit menu floating above the selection (below it when there is no room).
const (
	touchHandleHitSize = float32(44)
	touchKnobSize      = float32(10)
	touchBarWidth      = float32(2)
	touchExtent        = float32(12)
	touchMenuHeight    = float32(32)
)

// touchMenuItem is one command in a touch selection edit menu.
type touchMenuItem struct {
	label string
	run   func(w *gpui.Window)
}

// touchSel is the shared long-press selection state machine used by Input,
// TextArea and TextView. A long press selects the word under the finger;
// while the finger stays down and moves, the selection's moving end follows
// it; when the finger lifts, grab handles and the edit menu appear. Handles
// can then be dragged (mouse or touch) to move either end, crossing past
// the other end to reverse the selection.
type touchSel struct {
	active       bool
	menuOpen     bool
	longPressing bool
	fixedAnchor  int // word start the long-press drag extends from
	dragging     bool
	dragIsAnchor bool // the dragged endpoint is edit.anchor (vs edit.cursor)
	dragOffX     float32
	dragOffY     float32
	// menuHandles are the focus handles of the current edit menu's
	// buttons: pressing one focuses it, which must not hide the menu
	// before the click completes.
	menuHandles []gpui.FocusHandle
}

func (s *touchSel) menuFocused(w *gpui.Window) bool {
	fh := w.Focused()
	for _, h := range s.menuHandles {
		if h.IsValid() && h == fh {
			return true
		}
	}
	return false
}

func (s *touchSel) reset() { *s = touchSel{} }

// deactivate turns the touch selection off without touching the host's edit
// selection (used after the host's own editing already replaced it).
func (s *touchSel) deactivate() {
	s.active = false
	s.menuOpen = false
	s.longPressing = false
	s.dragging = false
}

// touchHost is implemented by controls that offer touch selection. All
// offsets are rune indices into touchText; caret boxes are in window
// coordinates.
type touchHost interface {
	touchText() string
	// touchOffsetAt maps a point to the nearest text position (clamped).
	touchOffsetAt(w *gpui.Window, pos geometry.Point[geometry.Pixels]) (int, bool)
	// touchInsideText reports whether a long press at pos lands on text.
	touchInsideText(w *gpui.Window, pos geometry.Point[geometry.Pixels]) bool
	// touchCaretBox returns the caret line box at runeIx in window
	// coordinates, and whether it is inside the host's viewport.
	touchCaretBox(w *gpui.Window, runeIx int) (x, y, h float32, visible bool)
	touchAnchorCursor() (anchor, cursor int)
	touchSetSelection(w *gpui.Window, anchor, cursor int)
	touchRootBounds() geometry.Bounds[geometry.Pixels]
	touchFocus(w *gpui.Window)
	// touchIsFocused reports whether the host currently holds keyboard
	// focus; a touch selection's handles and menu only show while it does
	// (focusing another control ends the previous touch selection).
	touchIsFocused(w *gpui.Window) bool
	touchMenuItems(w *gpui.Window) []touchMenuItem
	// touchDropSelection collapses the host's edit selection to its caret.
	touchDropSelection()
}

// touchWordRangeRunes returns the rune range of the word (or whitespace run,
// or single other character) under a rune index, following the editor's
// double-click character classes.
func touchWordRangeRunes(text string, ix int) (int, int) {
	runes := []rune(text)
	if len(runes) == 0 {
		return 0, 0
	}
	if ix < 0 {
		ix = 0
	}
	if ix >= len(runes) {
		ix = len(runes) - 1
	}
	kind := charKindOf(runes[ix])
	connects := func(r rune) bool {
		nk := charKindOf(r)
		return (kind == kindWord && nk == kindWord) || (kind == kindWhitespace && nk == kindWhitespace)
	}
	start := ix
	for start > 0 && connects(runes[start-1]) {
		start--
	}
	end := ix + 1
	for end < len(runes) && connects(runes[end]) {
		end++
	}
	return start, end
}

func orderedRange(a, b int) (int, int) {
	if a > b {
		return b, a
	}
	return a, b
}

// longPress handles one phased long-press event for the host.
func (s *touchSel) longPress(host touchHost, w *gpui.Window, ev platform.LongPressEvent) {
	switch ev.Phase {
	case platform.TouchPhaseStarted:
		if s.active {
			if ix, ok := host.touchOffsetAt(w, ev.StartPosition); ok {
				anchor, cursor := host.touchAnchorCursor()
				lo, hi := orderedRange(anchor, cursor)
				if ix >= lo && ix <= hi {
					// Long-pressing inside the existing selection keeps
					// it and brings the menu back.
					s.menuOpen = true
					w.Refresh()
					return
				}
			}
		}
		if !host.touchInsideText(w, ev.StartPosition) {
			return
		}
		ix, ok := host.touchOffsetAt(w, ev.StartPosition)
		if !ok {
			return
		}
		a, b := touchWordRangeRunes(host.touchText(), ix)
		s.active = true
		s.longPressing = true
		s.menuOpen = false
		s.dragging = false
		s.fixedAnchor = a
		host.touchFocus(w)
		host.touchSetSelection(w, a, b)
		w.Refresh()
	case platform.TouchPhaseMoved:
		if !s.longPressing {
			return
		}
		ix, ok := host.touchOffsetAt(w, ev.Position)
		if !ok {
			return
		}
		host.touchSetSelection(w, s.fixedAnchor, ix)
		w.Refresh()
	case platform.TouchPhaseEnded, platform.TouchPhaseCancelled:
		if s.longPressing {
			s.longPressing = false
			s.menuOpen = true
			w.Refresh()
		}
	}
}

// pressInside handles a primary-button press inside the host: inside the
// touch selection it brings the menu back; elsewhere it drops the touch
// selection (and lets the host's own press handling proceed).
func (s *touchSel) pressInside(host touchHost, w *gpui.Window, pos geometry.Point[geometry.Pixels]) {
	if !s.active || s.dragging {
		return
	}
	if ix, ok := host.touchOffsetAt(w, pos); ok {
		anchor, cursor := host.touchAnchorCursor()
		lo, hi := orderedRange(anchor, cursor)
		if ix >= lo && ix <= hi {
			s.menuOpen = true
			w.Refresh()
			return
		}
	}
	s.drop(host, w)
}

// drop ends the touch selection and collapses the host's edit selection.
func (s *touchSel) drop(host touchHost, w *gpui.Window) {
	if host != nil {
		host.touchDropSelection()
	}
	s.reset()
	if w != nil {
		w.Refresh()
	}
}

// outsidePress drops the touch selection when a primary press lands outside
// the host root, the menu, and any in-progress handle drag.
func (s *touchSel) outsidePress(host touchHost, w *gpui.Window, ev platform.MouseDownEvent, menu *elements.Div) {
	if !s.active || s.dragging || ev.Button != platform.ButtonLeft {
		return
	}
	if menu != nil {
		b := w.ElementBounds(menu)
		if b.Size.Width.AsF32() > 0 && geometry.BoundsContains(b, ev.Position) {
			return
		}
	}
	root := host.touchRootBounds()
	if root.Size.Width.AsF32() > 0 && geometry.BoundsContains(root, ev.Position) {
		return
	}
	s.drop(host, w)
}

func (s *touchSel) beginDrag(host touchHost, w *gpui.Window, isStart bool, pos geometry.Point[geometry.Pixels]) {
	anchor, cursor := host.touchAnchorCursor()
	lo, hi := orderedRange(anchor, cursor)
	caretIx := hi
	s.dragIsAnchor = anchor > cursor
	if isStart {
		caretIx = lo
		s.dragIsAnchor = anchor <= cursor
	}
	x, y, h, _ := host.touchCaretBox(w, caretIx)
	s.dragging = true
	s.menuOpen = false
	s.dragOffX = x - pos.X.AsF32()
	s.dragOffY = (y + h/2) - pos.Y.AsF32()
	w.Refresh()
}

func (s *touchSel) dragMove(host touchHost, w *gpui.Window, pos geometry.Point[geometry.Pixels]) {
	if !s.dragging {
		return
	}
	tp := geometry.PointPixels(pos.X.AsF32()+s.dragOffX, pos.Y.AsF32()+s.dragOffY)
	ix, ok := host.touchOffsetAt(w, tp)
	if !ok {
		return
	}
	anchor, cursor := host.touchAnchorCursor()
	if s.dragIsAnchor {
		host.touchSetSelection(w, ix, cursor)
	} else {
		host.touchSetSelection(w, anchor, ix)
	}
	w.Refresh()
}

func (s *touchSel) endDrag(w *gpui.Window) {
	if !s.dragging {
		return
	}
	s.dragging = false
	s.menuOpen = true
	w.ReleasePointer()
	w.Refresh()
}

// buildHandle builds one grab handle at a caret box (window coordinates,
// converted to host-root-relative here). isStart places the knob above the
// line, otherwise below it.
func (s *touchSel) buildHandle(host touchHost, w *gpui.Window, idPrefix string, isStart bool, caretIx int, x, y, h float32) *elements.Div {
	t := themed(w)
	root := host.touchRootBounds()
	relX := x - root.Origin.X.AsF32()
	relY := y - root.Origin.Y.AsF32()
	hitTop := relY
	if isStart {
		hitTop -= touchExtent
	}
	edge := "end"
	if isStart {
		edge = "start"
	}
	handle := elements.NewDiv()
	handle.ID(idFor(idPrefix+"-handle", edge))
	hst := handle.StyleRef()
	hst.Absolute()
	hst.Left(px(relX - touchHandleHitSize/2))
	hst.Top(px(hitTop))
	hst.W(px(touchHandleHitSize))
	hst.H(px(h + touchExtent))
	hst.CursorPointer()

	barTop := relY - hitTop
	bar := elements.NewDiv()
	bar.StyleRef().Absolute()
	bar.StyleRef().Left(px(touchHandleHitSize/2 - touchBarWidth/2))
	bar.StyleRef().Top(px(barTop))
	bar.StyleRef().W(px(touchBarWidth))
	bar.StyleRef().H(px(h))
	bar.StyleRef().BgColor(t.Selection)
	handle.Child(bar)

	knobTop := barTop + h
	if isStart {
		knobTop = barTop - touchKnobSize
	}
	knob := elements.NewDiv()
	knob.StyleRef().Absolute()
	knob.StyleRef().Left(px(touchHandleHitSize/2 - touchKnobSize/2))
	knob.StyleRef().Top(px(knobTop))
	knob.StyleRef().W(px(touchKnobSize))
	knob.StyleRef().H(px(touchKnobSize))
	knob.StyleRef().Rounded(abs(touchKnobSize / 2))
	knob.StyleRef().BgColor(t.Selection)
	handle.Child(knob)

	handle.OnMouseDown(func(ev platform.MouseDownEvent, w *gpui.Window) {
		if ev.Button != platform.ButtonLeft {
			return
		}
		s.beginDrag(host, w, isStart, ev.Position)
		if hb, ok := w.ListenerHitbox(); ok {
			w.CapturePointer(hb.ID)
		}
		w.StopPropagation()
	})
	handle.OnTouchDrag(func(ev platform.TouchDragEvent, w *gpui.Window) {
		switch ev.Phase {
		case platform.TouchPhaseStarted:
			s.beginDrag(host, w, isStart, ev.Position)
			w.StopPropagation()
		case platform.TouchPhaseMoved:
			s.dragMove(host, w, ev.Position)
			w.StopPropagation()
		case platform.TouchPhaseEnded, platform.TouchPhaseCancelled:
			s.endDrag(w)
			w.StopPropagation()
		}
	})
	handle.OnMouseMove(func(ev platform.MouseMoveEvent, w *gpui.Window) {
		if s.dragging && ev.Dragging() {
			s.dragMove(host, w, ev.Position)
		}
	})
	handle.OnMouseUp(func(_ platform.MouseUpEvent, w *gpui.Window) {
		s.endDrag(w)
	})
	return handle
}

// buildEditMenu builds the pill edit menu (Cut / Copy / Paste / Select All
// as applicable, supplied by the host) in host-root-relative coordinates
// from the selection anchor box in window coordinates.
func (s *touchSel) buildEditMenu(host touchHost, w *gpui.Window, idPrefix string, items []touchMenuItem, anchorX0, anchorY0, anchorX1, anchorY1 float32, nonEmpty bool) *elements.Div {
	t := themed(w)
	root := host.touchRootBounds()
	menuW := float32(0)
	for i, it := range items {
		menuW += float32(runeCount(it.label))*8 + 28
		if i > 0 {
			menuW++
		}
	}
	centerX := (anchorX0 + anchorX1) / 2
	left := clampF32(centerX-menuW/2, root.Origin.X.AsF32()+4, root.Origin.X.AsF32()+root.Size.Width.AsF32()-menuW-4)
	if left < root.Origin.X.AsF32()+4 {
		left = root.Origin.X.AsF32() + 4
	}
	top := anchorY0 - 8 - touchMenuHeight
	if top < 0 {
		// No room above the selection in the window: place below it.
		top = anchorY1 + 8
	}
	_ = nonEmpty

	s.menuHandles = s.menuHandles[:0]
	menu := elements.NewDiv()
	menu.ID(idFor(idPrefix+"-menu", nil))
	mst := menu.StyleRef()
	mst.Absolute()
	mst.Left(px(left - root.Origin.X.AsF32()))
	mst.Top(px(top - root.Origin.Y.AsF32()))
	mst.Flex()
	mst.ItemsCenter()
	mst.BgColor(t.PopoverBackground)
	mst.SetBorderColor(t.Border)
	mst.Border(abs(1))
	mst.Rounded(abs(8))
	mst.OverflowHidden()
	for i, it := range items {
		if i > 0 {
			sep := elements.NewDiv()
			sep.StyleRef().W(px(1))
			sep.StyleRef().H(px(20))
			sep.StyleRef().BgColor(t.Border)
			menu.Child(sep)
		}
		it := it
		btn := NewButton(it.label).Variant(ButtonGhost).Size(SizeMd)
		s.menuHandles = append(s.menuHandles, btn.focus)
		btn.OnClick(func(_ gpui.ClickEvent, w *gpui.Window) {
			it.run(w)
		})
		menu.Child(btn)
	}
	return menu
}

// overlay builds the handles and (when open) the edit menu for the active
// touch selection, in host-root-relative coordinates. The returned menu
// element (nil when absent) lets the host record its bounds for
// outside-press handling.
func (s *touchSel) overlay(host touchHost, w *gpui.Window, idPrefix string) ([]gpui.Element, *elements.Div) {
	if !s.active {
		return nil, nil
	}
	if !host.touchIsFocused(w) && !s.menuFocused(w) {
		// Another control holds focus: hide handles and menu without
		// dropping the selection state (clicking back into the
		// selected text brings the menu back).
		return nil, nil
	}
	anchor, cursor := host.touchAnchorCursor()
	lo, hi := orderedRange(anchor, cursor)
	var out []gpui.Element
	var menu *elements.Div
	nonEmpty := lo != hi
	ax0, ay0, ax1, ay1 := float32(0), float32(0), float32(0), float32(0)
	anyVisible := false
	if nonEmpty {
		if x, y, h, vis := host.touchCaretBox(w, lo); vis {
			out = append(out, s.buildHandle(host, w, idPrefix, true, lo, x, y, h))
			ax0, ay0, ax1, ay1 = x, y, x, y+h
			anyVisible = true
		}
		if x, y, h, vis := host.touchCaretBox(w, hi); vis {
			out = append(out, s.buildHandle(host, w, idPrefix, false, hi, x, y, h))
			if !anyVisible {
				ax0, ay0, ax1, ay1 = x, y, x, y+h
			} else {
				if x < ax0 {
					ax0 = x
				}
				if x > ax1 {
					ax1 = x
				}
				if y < ay0 {
					ay0 = y
				}
				if y+h > ay1 {
					ay1 = y + h
				}
			}
			anyVisible = true
		}
	}
	if s.menuOpen && !s.dragging {
		items := host.touchMenuItems(w)
		if len(items) > 0 {
			if !nonEmpty {
				if x, y, h, vis := host.touchCaretBox(w, lo); vis {
					ax0, ay0, ax1, ay1 = x, y, x, y+h
					anyVisible = true
				}
			}
			if anyVisible {
				top := ay0
				bottom := ay1
				if nonEmpty {
					top -= touchExtent
					bottom += touchExtent
				}
				menu = s.buildEditMenu(host, w, idPrefix, items, ax0, top, ax1, bottom, nonEmpty)
				out = append(out, menu)
			}
		}
	}
	return out, menu
}

// touchEditMenuItems builds the conditional Cut/Copy/Paste/Select All item
// list shared by the editable touch hosts: items that cannot apply right
// now are left out rather than disabled.
func touchEditMenuItems(editable, copyable, canSelectAll bool, onCut, onCopy, onPaste, onSelectAll func(w *gpui.Window)) []touchMenuItem {
	var items []touchMenuItem
	if editable && copyable {
		items = append(items, touchMenuItem{label: "Cut", run: onCut})
	}
	if copyable {
		items = append(items, touchMenuItem{label: "Copy", run: onCopy})
	}
	if editable {
		items = append(items, touchMenuItem{label: "Paste", run: onPaste})
	}
	if canSelectAll {
		items = append(items, touchMenuItem{label: "Select All", run: onSelectAll})
	}
	return items
}

// selectedRunesText returns the runes [a,b) of s as a string.
func selectedRunesText(s string, a, b int) string {
	rr := []rune(s)
	a = clampInt(a, 0, len(rr))
	b = clampInt(b, a, len(rr))
	return string(rr[a:b])
}

// --- Input touch host ---

func (in *Input) touchText() string { return in.displayText() }

func (in *Input) touchOffsetAt(w *gpui.Window, pos geometry.Point[geometry.Pixels]) (int, bool) {
	b, lay, ok := in.touchGeom(w)
	if !ok || b.Size.Width.AsF32() <= 0 {
		return 0, false
	}
	byteIx := lay.ClosestIndexForX(geometry.Px(pos.X.AsF32() - b.Origin.X.AsF32()))
	return clampInt(byteToRune(in.displayText(), byteIx), 0, runeCount(in.edit.value)), true
}

func (in *Input) touchInsideText(w *gpui.Window, pos geometry.Point[geometry.Pixels]) bool {
	b, _, ok := in.touchGeom(w)
	if !ok {
		return false
	}
	x, y := pos.X.AsF32(), pos.Y.AsF32()
	return x >= b.Origin.X.AsF32()-1 && x <= b.Origin.X.AsF32()+b.Size.Width.AsF32()+1 &&
		y >= b.Origin.Y.AsF32()-2 && y <= b.Origin.Y.AsF32()+b.Size.Height.AsF32()+2
}

func (in *Input) touchCaretBox(w *gpui.Window, runeIx int) (float32, float32, float32, bool) {
	b, lay, ok := in.touchGeom(w)
	if !ok {
		return 0, 0, 0, false
	}
	byteIx := runeToByte(in.displayText(), clampInt(runeIx, 0, runeCount(in.edit.value)))
	x := b.Origin.X.AsF32() + lay.XForIndex(byteIx).AsF32()
	y := b.Origin.Y.AsF32()
	h := lay.Ascent.AsF32() + lay.Descent.AsF32()
	if h <= 0 {
		h = textLineHeight(in.size)
	}
	root := in.frame
	visible := root.Size.Width.AsF32() > 0 &&
		x >= root.Origin.X.AsF32() && x <= root.Origin.X.AsF32()+root.Size.Width.AsF32() &&
		y >= root.Origin.Y.AsF32() && y < root.Origin.Y.AsF32()+root.Size.Height.AsF32()
	return x, y, h, visible
}

func (in *Input) touchAnchorCursor() (int, int) { return in.edit.anchor, in.edit.cursor }

func (in *Input) touchSetSelection(w *gpui.Window, anchor, cursor int) {
	n := runeCount(in.edit.value)
	in.edit.anchor = clampInt(anchor, 0, n)
	in.edit.cursor = clampInt(cursor, 0, n)
	in.edit.selecting = in.edit.anchor != in.edit.cursor
}

func (in *Input) touchRootBounds() geometry.Bounds[geometry.Pixels] { return in.frame }

func (in *Input) touchFocus(w *gpui.Window) { w.Focus(in.handle) }

func (in *Input) touchIsFocused(w *gpui.Window) bool {
	return !in.handle.IsValid() || w.Focused() == in.handle
}

func (in *Input) touchDropSelection() {
	in.edit.anchor = in.edit.cursor
	in.edit.selecting = false
}

func (in *Input) touchSelectionText() string {
	a, b, ok := in.edit.selection()
	if !ok {
		return ""
	}
	return selectedRunesText(in.edit.value, a, b)
}

func (in *Input) touchMenuItems(w *gpui.Window) []touchMenuItem {
	editable := !in.disabled && !in.readOnly
	sel := in.touchSelectionText()
	copyable := sel != "" && !in.masked
	n := runeCount(in.edit.value)
	a, b, _ := in.edit.selection()
	canSelectAll := n > 0 && !(a == 0 && b == n)
	notify := func() {
		if in.onChange != nil {
			in.onChange(in.edit.value, w)
		}
	}
	return touchEditMenuItems(editable, copyable, canSelectAll,
		func(w *gpui.Window) { // Cut
			CopyToClipboard(w, in.touchSelectionText())
			in.edit.deleteSelection()
			in.touch.reset()
			notify()
			w.Refresh()
		},
		func(w *gpui.Window) { // Copy (closes the menu, keeps selection)
			CopyToClipboard(w, in.touchSelectionText())
			in.touch.menuOpen = false
			w.Refresh()
		},
		func(w *gpui.Window) { // Paste
			text, ok := touchClipboardText(w)
			if !ok {
				return
			}
			text = strings.ReplaceAll(text, "\r\n", " ")
			text = strings.ReplaceAll(text, "\n", " ")
			text = strings.ReplaceAll(text, "\r", " ")
			in.edit.insert(text)
			in.touch.reset()
			notify()
			w.Refresh()
		},
		func(w *gpui.Window) { // Select All
			in.edit.selectAll()
			w.Refresh()
		})
}

// --- TextArea touch host ---

func (ta *TextArea) touchText() string { return ta.edit.value }

func (ta *TextArea) touchOffsetAt(w *gpui.Window, pos geometry.Point[geometry.Pixels]) (int, bool) {
	if len(ta.lineRefs) == 0 {
		return 0, false
	}
	li := ta.lineIndexAtY(w, pos.Y.AsF32())
	ref := &ta.lineRefs[li]
	b, lay, ok := ta.lineGeom(w, li)
	if !ok {
		return ref.start, true
	}
	lh := ta.lh
	if lh <= 0 {
		lh = textLineHeight(ta.size)
	}
	local := geometry.PointPixels(pos.X.AsF32()-b.Origin.X.AsF32(), pos.Y.AsF32()-b.Origin.Y.AsF32())
	var byteIx int
	if lay.Wrapped != nil {
		byteIx, _, _ = lay.Wrapped.IndexForPosition(local, geometry.Px(lh))
	} else {
		byteIx = lay.ClosestIndexForX(local.X)
	}
	ix := ref.start + byteToRune(ref.text, byteIx)
	return clampInt(ix, 0, runeCount(ta.edit.value)), true
}

func (ta *TextArea) lineIndexAtY(w *gpui.Window, y float32) int {
	best := 0
	bestDist := float32(1e9)
	for i := range ta.lineRefs {
		b, _, ok := ta.lineGeom(w, i)
		if !ok {
			continue
		}
		top, bottom := b.Origin.Y.AsF32(), b.Origin.Y.AsF32()+b.Size.Height.AsF32()
		if y >= top-2 && y <= bottom+2 {
			return i
		}
		d := top - y
		if y > bottom {
			d = y - bottom
		}
		if d < bestDist {
			bestDist = d
			best = i
		}
	}
	return best
}

func (ta *TextArea) touchInsideText(w *gpui.Window, pos geometry.Point[geometry.Pixels]) bool {
	for i := range ta.lineRefs {
		b, _, ok := ta.lineGeom(w, i)
		if !ok {
			continue
		}
		x, y := pos.X.AsF32(), pos.Y.AsF32()
		if x >= b.Origin.X.AsF32()-2 && x <= b.Origin.X.AsF32()+b.Size.Width.AsF32()+1 &&
			y >= b.Origin.Y.AsF32()-2 && y <= b.Origin.Y.AsF32()+b.Size.Height.AsF32()+2 {
			return true
		}
	}
	return false
}

func (ta *TextArea) touchCaretBox(w *gpui.Window, runeIx int) (float32, float32, float32, bool) {
	if len(ta.lineRefs) == 0 {
		return 0, 0, 0, false
	}
	_, _, lineStart, _ := lineInfo(ta.edit.value, clampInt(runeIx, 0, runeCount(ta.edit.value)))
	li := 0
	for i := range ta.lineRefs {
		if ta.lineRefs[i].start <= lineStart {
			li = i
		}
	}
	ref := &ta.lineRefs[li]
	b, lay, ok := ta.lineGeom(w, li)
	if !ok {
		return 0, 0, 0, false
	}
	byteIx := runeToByte(ref.text, clampInt(runeIx-ref.start, 0, runeCount(ref.text)))
	lh := ta.lh
	if lh <= 0 {
		lh = textLineHeight(ta.size)
	}
	var x, y float32
	if lay.Wrapped != nil {
		pt, ok := lay.Wrapped.PositionForIndex(byteIx, geometry.Px(lh))
		if !ok {
			return 0, 0, 0, false
		}
		x = b.Origin.X.AsF32() + pt.X.AsF32()
		y = b.Origin.Y.AsF32() + pt.Y.AsF32()
	} else {
		x = b.Origin.X.AsF32() + lay.XForIndex(byteIx).AsF32()
		y = b.Origin.Y.AsF32()
	}
	root := ta.frame
	visible := root.Size.Width.AsF32() > 0 &&
		x >= root.Origin.X.AsF32() && x <= root.Origin.X.AsF32()+root.Size.Width.AsF32() &&
		y >= root.Origin.Y.AsF32() && y < root.Origin.Y.AsF32()+root.Size.Height.AsF32()
	return x, y, lh, visible
}

func (ta *TextArea) touchAnchorCursor() (int, int) { return ta.edit.anchor, ta.edit.cursor }

func (ta *TextArea) touchSetSelection(w *gpui.Window, anchor, cursor int) {
	n := runeCount(ta.edit.value)
	ta.edit.anchor = clampInt(anchor, 0, n)
	ta.edit.cursor = clampInt(cursor, 0, n)
	ta.edit.selecting = ta.edit.anchor != ta.edit.cursor
}

func (ta *TextArea) touchRootBounds() geometry.Bounds[geometry.Pixels] { return ta.frame }

func (ta *TextArea) touchFocus(w *gpui.Window) { w.Focus(ta.handle) }

func (ta *TextArea) touchIsFocused(w *gpui.Window) bool {
	return !ta.handle.IsValid() || w.Focused() == ta.handle
}

func (ta *TextArea) touchDropSelection() {
	ta.edit.anchor = ta.edit.cursor
	ta.edit.selecting = false
}

func (ta *TextArea) touchSelectionText() string {
	a, b, ok := ta.edit.selection()
	if !ok {
		return ""
	}
	return selectedRunesText(ta.edit.value, a, b)
}

func (ta *TextArea) touchMenuItems(w *gpui.Window) []touchMenuItem {
	editable := !ta.disabled && !ta.readOnly
	sel := ta.touchSelectionText()
	copyable := sel != ""
	n := runeCount(ta.edit.value)
	a, b, _ := ta.edit.selection()
	canSelectAll := n > 0 && !(a == 0 && b == n)
	notify := func() {
		if ta.onChange != nil {
			ta.onChange(ta.edit.value, w)
		}
	}
	return touchEditMenuItems(editable, copyable, canSelectAll,
		func(w *gpui.Window) { // Cut
			CopyToClipboard(w, ta.touchSelectionText())
			ta.edit.deleteSelection()
			ta.touch.reset()
			notify()
			w.Refresh()
		},
		func(w *gpui.Window) { // Copy
			CopyToClipboard(w, ta.touchSelectionText())
			ta.touch.menuOpen = false
			w.Refresh()
		},
		func(w *gpui.Window) { // Paste
			text, ok := touchClipboardText(w)
			if !ok {
				return
			}
			ta.edit.insert(text)
			ta.touch.reset()
			notify()
			w.Refresh()
		},
		func(w *gpui.Window) { // Select All
			ta.edit.selectAll()
			w.Refresh()
		})
}

// touchRect is a selection highlight rectangle in window coordinates.
type touchRect struct{ x, y, w, h float32 }

// wrappedSelectionRects computes per-visual-line highlight rects for the
// rune range [la,lb) of text, from stored painted geometry. (Run
// backgrounds on wrapped text paint on the wrong visual line in the
// framework, so hosts paint these quads explicitly instead.)
func wrappedSelectionRects(bounds geometry.Bounds[geometry.Pixels], lay *text.LineLayout, text string, la, lb int, lh float32) []touchRect {
	if lay == nil || lb <= la {
		return nil
	}
	aB := runeToByte(text, la)
	bB := runeToByte(text, lb)
	var out []touchRect
	addSeg := func(segA, segB int) {
		if segA >= segB {
			return
		}
		if lay.Wrapped != nil {
			p0, ok0 := lay.Wrapped.PositionForIndex(segA, geometry.Px(lh))
			p1, ok1 := lay.Wrapped.PositionForIndex(segB, geometry.Px(lh))
			if !ok0 || !ok1 {
				return
			}
			out = append(out, touchRect{
				x: bounds.Origin.X.AsF32() + p0.X.AsF32(),
				y: bounds.Origin.Y.AsF32() + p0.Y.AsF32(),
				w: p1.X.AsF32() - p0.X.AsF32(),
				h: lh,
			})
			return
		}
		x0 := bounds.Origin.X.AsF32() + lay.XForIndex(segA).AsF32()
		x1 := bounds.Origin.X.AsF32() + lay.XForIndex(segB).AsF32()
		out = append(out, touchRect{x: x0, y: bounds.Origin.Y.AsF32(), w: x1 - x0, h: lh})
	}
	if lay.Wrapped != nil {
		for _, r := range lay.Wrapped.RowRanges(text) {
			s := r[0]
			if aB > s {
				s = aB
			}
			e := r[1]
			if bB < e {
				e = bB
			}
			addSeg(s, e)
		}
	} else {
		addSeg(aB, bB)
	}
	return out
}

// selectionQuadDiv builds one absolute highlight div in host-root-relative
// coordinates.
func selectionQuadDiv(t *theme.Theme, root geometry.Bounds[geometry.Pixels], r touchRect) *elements.Div {
	d := elements.NewDiv()
	st := d.StyleRef()
	st.Absolute()
	st.Left(px(r.x - root.Origin.X.AsF32()))
	st.Top(px(r.y - root.Origin.Y.AsF32()))
	st.W(px(r.w))
	st.H(px(r.h))
	st.BgColor(t.Selection)
	return d
}

// touchClipboardText reads the platform clipboard text, if any.
func touchClipboardText(w *gpui.Window) (string, bool) {
	if w == nil || w.PlatformWindow() == nil {
		return "", false
	}
	cw, ok := w.PlatformWindow().(interface {
		ReadClipboard() (platform.ClipboardItem, bool)
	})
	if !ok {
		return "", false
	}
	item, ok := cw.ReadClipboard()
	if !ok || item.Text == "" {
		return "", false
	}
	return item.Text, true
}
