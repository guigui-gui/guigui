// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

// Package textwidget provides a theme-free widget for displaying and editing text.
//
// [Text] displays read-only text by default. Use [Text.SetSelectable] to
// allow selection or [Text.SetEditable] to allow both selection and editing.
// Text indices are UTF-8 byte offsets. Hard line breaks separate logical
// lines, each of which can wrap onto several visual lines.
package textwidget

import (
	"image"
	"image/color"
	"io"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/text/language"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/textwidget/internal/font"
	"github.com/guigui-gui/guigui/textwidget/internal/piecetable"
	"github.com/guigui-gui/guigui/textwidget/internal/textstyle"
	"github.com/guigui-gui/guigui/textwidget/internal/textutil"
)

var (
	textEventValueChanged            guigui.EventKey = guigui.GenerateEventKey()
	textEventValueChangedWithoutText guigui.EventKey = guigui.GenerateEventKey()
	textEventScrollDelta             guigui.EventKey = guigui.GenerateEventKey()
	textEventScrollIntoView          guigui.EventKey = guigui.GenerateEventKey()
	textEventInsertionStyleReset     guigui.EventKey = guigui.GenerateEventKey()
)

// HorizontalAlign selects the horizontal alignment of each line.
// [HorizontalAlignStart] and [HorizontalAlignEnd] currently align to the
// left and right, respectively, regardless of text direction.
type HorizontalAlign int

const (
	HorizontalAlignStart  HorizontalAlign = HorizontalAlign(textutil.HorizontalAlignStart)
	HorizontalAlignCenter HorizontalAlign = HorizontalAlign(textutil.HorizontalAlignCenter)
	HorizontalAlignEnd    HorizontalAlign = HorizontalAlign(textutil.HorizontalAlignEnd)
	HorizontalAlignLeft   HorizontalAlign = HorizontalAlign(textutil.HorizontalAlignLeft)
	HorizontalAlignRight  HorizontalAlign = HorizontalAlign(textutil.HorizontalAlignRight)
)

// VerticalAlign selects the vertical alignment of the text within its bounds.
type VerticalAlign int

const (
	VerticalAlignTop    VerticalAlign = VerticalAlign(textutil.VerticalAlignTop)
	VerticalAlignMiddle VerticalAlign = VerticalAlign(textutil.VerticalAlignMiddle)
	VerticalAlignBottom VerticalAlign = VerticalAlign(textutil.VerticalAlignBottom)
)

// WrapMode selects how visual lines wrap when text exceeds the available width.
type WrapMode int

const (
	// WrapModeNone disables automatic wrapping; content extends past the
	// available width and only the explicit hard line breaks in the source
	// text introduce new visual lines.
	WrapModeNone WrapMode = WrapMode(textutil.WrapModeNone)

	// WrapModeNormal wraps at Unicode line break opportunities. These
	// coincide with word boundaries in most cases, but not always.
	WrapModeNormal WrapMode = WrapMode(textutil.WrapModeNormal)

	// WrapModeAnywhere wraps at any grapheme cluster boundary, breaking
	// inside words when needed to fit the available width.
	WrapModeAnywhere WrapMode = WrapMode(textutil.WrapModeAnywhere)
)

// LineHeightMode selects how a visual line's height responds to the font
// sizes on it.
type LineHeightMode int

const (
	// LineHeightModeFixed gives every visual line the same height. Text
	// larger than the line height overflows into the adjacent lines.
	LineHeightModeFixed LineHeightMode = LineHeightMode(textutil.LineHeightModeFixed)

	// LineHeightModeFlexible sizes each visual line to fit the largest font
	// on it: the line height and the baseline scale by the ratio of that
	// font's size to the base font size.
	LineHeightModeFlexible LineHeightMode = LineHeightMode(textutil.LineHeightModeFlexible)
)

// Text displays selectable and editable text. Before drawing, set
// [Text.SetFontSize], [Text.SetLineHeight], [Text.SetTextColor] and the
// colors for any enabled editing and selection features.
type Text struct {
	guigui.DefaultWidget

	store textStore

	// contentCache holds data derived from the store's content, rebuilt
	// lazily after an edit.
	contentCache textContentCache

	nextTextSet   bool
	nextText      string
	nextSelectAll bool
	textInited    bool

	baseStyle textStyle

	// overrideStyleRuns holds the ranged style overrides, with byte offsets
	// into the committed text. Brought up to date lazily by
	// [Text.ensureOverrideStyleRuns] when [textStore.Generation] advances
	// past overrideStyleRunsValidGeneration.
	overrideStyleRuns                textstyle.Runs
	overrideStyleRunsValidGeneration int64

	// textEditsBuf is scratch for replaying the store's positional edits in
	// [Text.ensureOverrideStyleRuns].
	textEditsBuf []textEdit

	// newOverrideStyleRunsBuf is scratch for the incoming overrides in
	// [Text.SetOverrideStylesInRange]'s unchanged-replacement check.
	newOverrideStyleRunsBuf textstyle.Runs

	// oldOverrideStyleRunsBuf is scratch for the current overrides in
	// [Text.SetOverrideStylesInRange]'s unchanged-replacement check.
	oldOverrideStyleRunsBuf textstyle.Runs

	// insertionStyle holds the style overrides applied to the next text
	// inserted at the caret. See [Text.SetInsertionStyle].
	insertionStyle textstyle.Style

	// storeCallbacksSet reports whether the widget's callbacks have been
	// registered on the store.
	storeCallbacksSet bool

	// faceRunsBuf is the reusable buffer for [Text.appendFaceRunsForStyle]
	// results, with byte offsets into the committed text. Each user records
	// the buffer length before appending and truncates back to it with a
	// deferred slices.Delete, so users may nest ([Text.Draw] reaches
	// [Text.textHeight] through [Text.restrictedTextToDraw]).
	faceRunsBuf []textutil.FaceRun

	// renderingFaceRunsBuf is the reusable buffer for the face runs of
	// [Text.renderingStyleRuns] while an IME composition is active. Same
	// nesting-safe truncation discipline as [Text.faceRunsBuf].
	renderingFaceRunsBuf []textutil.FaceRun

	// renderingStyleRunsBuf is the reusable buffer for
	// [Text.renderingStyleRuns] results.
	renderingStyleRunsBuf textstyle.Runs

	// lastMetricStyleFingerprint is the metric styles' fingerprint at the
	// last size measurement, so cached sizes reset when a metric style
	// changes.
	lastMetricStyleFingerprint uint64

	selectable bool
	editable   bool

	// richTextEditable sets whether pasting applies the ranged styles copied
	// along with the text.
	richTextEditable bool

	multiline                   bool
	wrapMode                    textutil.WrapMode
	caretStatic                 bool
	keepTailingSpace            bool
	selectionVisibleWhenUnfocus bool
	ellipsisString              string

	// wrapWidth keeps wrapping tied to a viewport even when the widget bounds
	// are widened to cover horizontally overflowing content.
	wrapWidth int

	// maskRune, when non-zero, is drawn in place of every grapheme cluster of
	// the value. The zero value disables masking.
	maskRune rune

	dragState textDragState

	// shiftSelectionSide is the selection endpoint moved by Shift and arrow keys.
	shiftSelectionSide SelectionSide

	caret textCaret

	// widgetBoundsRect is the widget's own bounds rectangle, captured by
	// [Text.Layout] for callers that resolve positions against it. Invalid
	// until [Text.Layout] has run.
	widgetBoundsRect image.Rectangle

	tmpClipboard string

	sizeCache textSizeCache

	// lastFaceAttributes and lastFontFamilyID together fingerprint the face used
	// to size text, so cached sizes reset when either the render attributes or
	// the active font family changes.
	lastFaceAttributes font.Attributes
	lastFontFamilyID   uint64

	lastScale float64

	drawOptions textutil.DrawOptions

	prevStart              int
	prevEnd                int
	paddingForScrollOffset guigui.Padding

	onFocusChanged      func(context *guigui.Context, focused bool)
	onHandleButtonInput func(context *guigui.Context, widgetBounds *guigui.WidgetBounds) guigui.HandleInputResult

	// lastDispatchedUncommittedGen is the [textStore.Generation] value at the
	// most recent uncommitted dispatch, used to suppress redundant dispatches
	// (e.g. IME state replays that don't modify the text).
	lastDispatchedUncommittedGen int64

	// lastDispatchedCommittedGen is the [textStore.Generation] value at the
	// most recent committed dispatch. Committed dispatches are suppressed
	// until the store advances past it, filtering focus-loss commits on
	// unchanged buffers.
	lastDispatchedCommittedGen int64

	// firstLogicalLineInViewport is the logical-line index that sits at
	// widget-local Y=0. The zero value means line 0 at the top; virtualizing
	// parents set it via [Text.SetFirstLogicalLineInViewport] so drawing,
	// hit-testing, and caret positioning work relative to the viewport.
	firstLogicalLineInViewport int

	// hotspotRanges are the interactive byte ranges set via
	// [Text.SetHotspotRanges], brought up to date with the content lazily
	// by [Text.ensureHotspotRanges] when [textStore.Generation] advances
	// past hotspotRangesValidGeneration.
	hotspotRanges                []TextRange
	hotspotRangesValidGeneration int64

	// hotspotBoundsBuf is scratch for one hotspot range's rectangles.
	hotspotBoundsBuf []image.Rectangle

	// pressedHotspotRange is the hotspot range the active press started on.
	// It is meaningful only while hotspotPressed is true.
	pressedHotspotRange TextRange

	// hotspotPressSelectionStart and hotspotPressSelectionEnd are the
	// selection when the active press started, distinguishing a selection
	// made during the press from a preexisting one. They are meaningful
	// only while hotspotPressed is true.
	hotspotPressSelectionStart int
	hotspotPressSelectionEnd   int

	// hotspotPressed reports whether the active mouse press started on a
	// hotspot range.
	hotspotPressed bool
}

// OnValueChanged registers a handler for edits and commits, including undo
// and redo of style changes. Single-line Enter always commits. Losing focus
// commits pending edits, and programmatic value replacements commit immediately.
func (t *Text) OnValueChanged(f func(context *guigui.Context, text string, committed bool)) {
	guigui.SetEventHandler(t, textEventValueChanged, f)
}

// OnValueChangedWithoutText sets a handler that fires under the same
// conditions as [Text.OnValueChanged] but is not given the current text, so
// the value is not materialized into a string on every change.
func (t *Text) OnValueChangedWithoutText(f func(context *guigui.Context, committed bool)) {
	guigui.SetEventHandler(t, textEventValueChangedWithoutText, f)
}

// dispatchValueChanged dispatches a value-changed event, suppressing it when
// the store's generation hasn't moved past the relevant tracker. Uncommitted
// dispatches are gated on lastDispatchedUncommittedGen (so IME state replays
// at the same generation are filtered); committed dispatches are gated on
// lastDispatchedCommittedGen (so focus-loss commits on unchanged buffers are
// filtered, while still firing the commit that follows a real edit).
//
// force bypasses the committed gate, so an explicit commit gesture (pressing
// Enter) is dispatched even when the value equals the last committed value.
// force is meaningful only for committed dispatches.
func (t *Text) dispatchValueChanged(committed bool, force bool) {
	gen := t.store.Generation()
	if committed {
		if !force && gen == t.lastDispatchedCommittedGen {
			return
		}
		t.lastDispatchedCommittedGen = gen
	} else {
		if gen == t.lastDispatchedUncommittedGen {
			return
		}
		t.lastDispatchedUncommittedGen = gen
	}
	guigui.DispatchEventLazy(t, textEventValueChanged, func() (string, bool) {
		return t.stringValue(), committed
	})
	guigui.DispatchEvent(t, textEventValueChangedWithoutText, committed)
}

// OnHandleButtonInput sets a handler that runs before the built-in key bindings.
// Return a zero [guigui.HandleInputResult] to let Text continue handling the input.
func (t *Text) OnHandleButtonInput(f func(context *guigui.Context, widgetBounds *guigui.WidgetBounds) guigui.HandleInputResult) {
	t.onHandleButtonInput = f
}

// OnScrollDelta registers a handler invoked when input handling needs the
// containing scrollable area to scroll by a delta in pixels.
func (t *Text) OnScrollDelta(f func(context *guigui.Context, deltaX, deltaY float64)) {
	guigui.SetEventHandler(t, textEventScrollDelta, f)
}

// OnScrollIntoView registers a handler that receives the caret positions at
// both ends of the selection when it needs to be brought into view.
// For an empty selection, both positions are the same.
func (t *Text) OnScrollIntoView(f func(context *guigui.Context, start, end CaretScrollTarget)) {
	guigui.SetEventHandler(t, textEventScrollIntoView, f)
}

// contentHashForStateKey returns a 64-bit fingerprint of the current field
// contents, including the active IME composition (matching what [Text.Draw]
// and [Text.Measure] see).
func (t *Text) contentHashForStateKey() uint64 {
	return t.contentCache.contentHash(&t.store)
}

// ensureLineByteOffsets refreshes the cached line byte offsets if the store
// has been mutated since the last call.
func (t *Text) ensureLineByteOffsets() {
	t.contentCache.ensureLineByteOffsets(&t.store)
}

// WriteStateKey implements [guigui.Widget.WriteStateKey].
func (t *Text) WriteStateKey(context *guigui.Context, w *guigui.StateKeyWriter) {
	w.WriteUint64(uint64(t.baseStyle.hAlign))
	w.WriteUint64(uint64(t.baseStyle.vAlign))
	textColor, _ := t.baseStyle.style.Color()
	writeColor(w, textColor)
	writeColor(w, t.baseStyle.selectionColor)
	writeColor(w, t.baseStyle.inactiveCompositionColor)
	writeColor(w, t.baseStyle.activeCompositionColor)
	writeColor(w, t.baseStyle.caretColor)
	w.WriteFloat64(t.baseStyle.scaleMinus1)
	italic, _ := t.baseStyle.style.Italic()
	w.WriteBool(italic)
	variations := t.baseStyle.style.Variations()
	w.WriteInt(len(variations))
	for _, v := range variations {
		w.WriteUint32(uint32(v.Tag))
		w.WriteFloat64(float64(v.Value))
	}
	features := t.baseStyle.style.Features()
	w.WriteInt(len(features))
	for _, f := range features {
		w.WriteUint32(uint32(f.Tag))
		w.WriteUint32(f.Value)
	}
	w.WriteFloat64(t.baseStyle.tabWidth)
	w.WriteFloat64(t.baseStyle.fontSize)
	w.WriteFloat64(t.baseStyle.lineHeight)
	w.WriteInt(int(t.baseStyle.lineHeightMode))
	w.WriteString(t.baseStyle.langString)
	w.WriteBool(t.selectable)
	w.WriteBool(t.editable)
	w.WriteBool(t.multiline)
	w.WriteUint64(uint64(t.wrapMode))
	w.WriteBool(t.caretStatic)
	w.WriteBool(t.keepTailingSpace)
	w.WriteBool(t.selectionVisibleWhenUnfocus)
	w.WriteString(t.ellipsisString)
	w.WriteInt(t.wrapWidth)
	w.WriteInt32(t.maskRune)
	writePadding(w, t.paddingForScrollOffset)
	selStart, selEnd := t.store.Selection()
	w.WriteInt(selStart)
	w.WriteInt(selEnd)
	w.WriteBool(t.store.IsFocused())
	w.WriteUint64(t.fontFamilyID())
	w.WriteUint64(t.contentHashForStateKey())
	t.ensureOverrideStyleRuns().WriteStateKey(w)
	// Only the insertion style's metric properties are written: they size the
	// caret and its line, while its other properties stay invisible until the
	// style materializes on the next insertion.
	t.insertionStyle.WriteMetricStateKey(w)
}

func (t *Text) resetCachedTextSize() {
	t.sizeCache.reset()
}

// SetWrapWidth sets the width text wraps at, keeping wrapping tied to a
// viewport even when the widget bounds are widened to cover horizontally
// overflowing content. A non-positive width wraps at the widget bounds.
func (t *Text) SetWrapWidth(width int) {
	t.wrapWidth = width
}

// LayoutWidth returns the width used to lay out the text within bounds: the
// wrap width when wrapping is bounded, else the bounds width.
func (t *Text) LayoutWidth(bounds image.Rectangle) int {
	if t.wrapMode != textutil.WrapModeNone && t.wrapWidth > 0 {
		return t.wrapWidth
	}
	return bounds.Dx()
}

func (t *Text) canHaveCaret() bool {
	return t.selectable || t.editable
}

// Build implements [guigui.Widget.Build].
func (t *Text) Build(context *guigui.Context, adder *guigui.ChildAdder) error {
	if t.canHaveCaret() {
		adder.AddWidget(&t.caret)
	}

	attrs := t.faceAttributes(false)
	fontFamilyID := t.fontFamilyID()
	if t.lastFaceAttributes != attrs || t.lastFontFamilyID != fontFamilyID {
		t.lastFaceAttributes = attrs
		t.lastFontFamilyID = fontFamilyID
		t.resetCachedTextSize()
	}
	if t.lastScale != context.Scale() {
		t.lastScale = context.Scale()
		t.resetCachedTextSize()
	}

	context.SetPassthrough(&t.caret, true)

	if t.selectable || t.editable {
		t.caret.text = t
	}

	if t.onFocusChanged == nil {
		t.onFocusChanged = t.handleFocusChanged
	}
	guigui.OnFocusChanged(t, t.onFocusChanged)

	return nil
}

func (t *Text) handleFocusChanged(context *guigui.Context, focused bool) {
	if !t.editable {
		return
	}
	if focused {
		t.store.Focus()
		t.caret.resetCounter()
		start, end := t.store.Selection()
		if start < 0 || end < 0 {
			t.doSelectAll()
		}
	} else {
		// End the IME session, committing any in-progress composition
		// so typed-but-uncommitted text is preserved rather than
		// discarded when focus moves away. The insertion style is kept:
		// it follows the caret, not the focus.
		t.store.Blur()
		t.commit(false)
	}
}

// Layout implements [guigui.Widget.Layout].
func (t *Text) Layout(context *guigui.Context, widgetBounds *guigui.WidgetBounds, layouter *guigui.ChildLayouter) {
	t.widgetBoundsRect = widgetBounds.Bounds()
	if t.canHaveCaret() {
		layouter.LayoutWidget(&t.caret, t.caretBounds(context, t.widgetBoundsRect))
	}
}

// SetSelectable sets whether the user can select read-only text.
// Editable text is always selectable.
func (t *Text) SetSelectable(selectable bool) {
	if t.selectable == selectable {
		return
	}
	t.selectable = selectable
	t.dragState.clearAnchor()
	t.shiftSelectionSide = SelectionSideNone
	if !t.selectable {
		t.setSelection(0, 0, SelectionSideNone, false)
	}
}

func (t *Text) isEqualToStringValue(text string) bool {
	return t.contentCache.isEqualToText(&t.store, text)
}

// stringValue returns the store's committed text. The remaining callers
// — value-changed event dispatch, [Text.Value], and the rare fallback
// path of [Text.textToDraw] — fire infrequently enough that the per-
// tick cache the function used to maintain is no longer worth its
// fields; per-tick consumers all read narrower ranges via
// [Text.stringValueWithRange].
func (t *Text) stringValue() string {
	return t.contentCache.text(&t.store)
}

func (t *Text) stringValueWithRange(start, end int) string {
	return t.contentCache.stringWithRange(&t.store, start, end, false)
}

// stringValueForRenderingRange returns the bytes of the rendering text
// (committed text with the active IME composition spliced in) in
// [start, end). Coordinates are in rendering space; clamped by
// [textStore.WriteTextForRenderingRangeTo].
func (t *Text) stringValueForRenderingRange(start, end int) string {
	return t.contentCache.stringWithRange(&t.store, start, end, true)
}

// stringValueForLineContaining returns the bytes of the logical line that
// contains byteOffset (clamped to the document) along with the line's
// starting byte offset, suitable for translating local↔global byte
// positions. It is used by per-caret textutil calls (word-boundary
// lookup, grapheme stepping) so they can scan the relevant logical line
// without materializing the whole document.
func (t *Text) stringValueForLineContaining(byteOffset int) (line string, lineStart int) {
	t.ensureLineByteOffsets()
	lineIdx := t.contentCache.lineByteOffsets.LineIndexForByteOffset(byteOffset)
	lineStart = t.contentCache.lineByteOffsets.ByteOffsetByLineIndex(lineIdx)
	lineEnd := t.store.TextLengthInBytes()
	if lineIdx+1 < t.contentCache.lineByteOffsets.LineCount() {
		lineEnd = t.contentCache.lineByteOffsets.ByteOffsetByLineIndex(lineIdx + 1)
	}
	return t.stringValueWithRange(lineStart, lineEnd), lineStart
}

func (t *Text) stringValueForRendering() string {
	return t.contentCache.textForRendering(&t.store)
}

// Value returns the current value, including any pending [Text.SetValue]
// replacement and excluding any uncommitted IME composition.
func (t *Text) Value() string {
	if t.nextTextSet {
		return t.nextText
	}
	return t.stringValue()
}

// HasValue reports whether the text has a non-empty value.
func (t *Text) HasValue() bool {
	if t.nextTextSet {
		return t.nextText != ""
	}
	return t.hasValueInField()
}

func (t *Text) hasValueInField() bool {
	return t.store.HasText()
}

// SetValue sets the text, deferring replacement while an edit is in progress.
func (t *Text) SetValue(text string) {
	if t.nextTextSet && t.nextText == text {
		return
	}
	if !t.nextTextSet && t.isEqualToStringValue(text) {
		return
	}
	if !t.editable {
		t.setText(text, false)
		return
	}

	// Do not call t.setText here. Update the actual value later.
	// For example, when a user is editing, the text should not be changed.
	// Another case is that SetMultiline might be called later.
	t.nextText = text
	t.nextTextSet = true
	t.resetCachedTextSize()
}

// ForceSetValue replaces the text immediately, even during an edit.
func (t *Text) ForceSetValue(text string) {
	t.setText(text, false)
}

// WriteValueTo writes the current value to w and returns the number of bytes
// written.
func (t *Text) WriteValueTo(w io.Writer) (int64, error) {
	if t.nextTextSet {
		n, err := io.WriteString(w, t.nextText)
		return int64(n), err
	}
	return t.store.WriteTextTo(w)
}

// WriteValueRangeTo writes the bytes of the current value in
// [startInBytes, endInBytes), clamped to the value, to w.
func (t *Text) WriteValueRangeTo(w io.Writer, startInBytes, endInBytes int) (int64, error) {
	if t.nextTextSet {
		l := len(t.nextText)
		startInBytes = min(max(startInBytes, 0), l)
		endInBytes = min(max(endInBytes, 0), l)
		if startInBytes >= endInBytes {
			return 0, nil
		}
		n, err := io.WriteString(w, t.nextText[startInBytes:endInBytes])
		return int64(n), err
	}
	return t.store.WriteTextRangeTo(w, startInBytes, endInBytes)
}

// ReadValueFrom resets the value to the bytes read from r until EOF and
// returns the number of bytes read. The undo history is cleared and the
// selection is reset to (0, 0). On a non-EOF error, the value is reset to
// empty and the error is returned.
func (t *Text) ReadValueFrom(r io.Reader) (int64, error) {
	n, err := t.store.ReadTextFrom(r)
	t.shiftSelectionSide = SelectionSideNone
	t.resetInsertionStyle()
	t.prevStart = 0
	t.prevEnd = 0
	t.nextText = ""
	t.nextTextSet = false
	t.textInited = true
	t.resetCachedTextSize()
	t.dispatchValueChanged(true, false)
	return n, err
}

// ReplaceValueAtSelection replaces the selection with text or inserts it
// at the caret if the selection is empty. It ignores an empty string.
func (t *Text) ReplaceValueAtSelection(text string) {
	if text == "" {
		return
	}
	t.replaceTextAtSelection(text)
	t.resetCachedTextSize()
}

// CommitWithCurrentInputValue discards any pending [Text.SetValue] replacement
// and commits the user's current edits.
func (t *Text) CommitWithCurrentInputValue() {
	t.nextText = ""
	t.nextTextSet = false
	t.dispatchValueChanged(true, false)
}

// SelectAll selects the entire value.
func (t *Text) SelectAll() {
	if t.nextTextSet {
		t.nextSelectAll = true
		return
	}
	t.doSelectAll()
}

func (t *Text) doSelectAll() {
	t.setSelection(0, t.store.TextLengthInBytes(), SelectionSideNone, false)
}

// Selection returns the selected byte range [start, end).
// For an empty selection, both offsets give the caret position.
func (t *Text) Selection() (start, end int) {
	return t.store.Selection()
}

// SetSelection sets the selection to [start, end) in bytes. Offsets inside a
// UTF-8 sequence are snapped to rune boundaries: an empty selection moves to
// the start of the rune containing it, and a non-empty one expands to cover
// whole runes.
func (t *Text) SetSelection(start, end int) {
	t.setSelection(start, end, SelectionSideNone, true)
}

// setSelection sets the selection to the range spanned by start and end and
// records the endpoint moved by Shift and arrow keys. shiftSide names that
// endpoint among the start and end arguments, before they are reordered.
func (t *Text) setSelection(start, end int, shiftSide SelectionSide, adjustScroll bool) bool {
	if start > end {
		start, end = end, start
		switch shiftSide {
		case SelectionSideStart:
			shiftSide = SelectionSideEnd
		case SelectionSideEnd:
			shiftSide = SelectionSideStart
		}
	}
	t.shiftSelectionSide = shiftSide

	if s, e := t.store.Selection(); s == start && e == end {
		return false
	}
	// The store commits any active IME composition before moving the
	// selection, which may materialize the insertion style over the committed
	// text; clear the insertion style only afterwards.
	t.store.SetSelection(start, end)
	t.resetInsertionStyle()

	if !adjustScroll {
		// The store snaps the selection to rune boundaries, so read the
		// resulting range back rather than reusing the arguments.
		t.prevStart, t.prevEnd = t.store.Selection()
	}

	return true
}

func (t *Text) replaceTextAtSelection(text string) {
	start, end := t.store.Selection()
	t.replaceTextAt(text, start, end, nil)
}

// replaceTextAt replaces the byte range spanned by start and end with text.
// When styleRuns is non-nil, the inserted text takes styleRuns (with byte
// offsets rebased to 0, applied at the insertion point) in place of the
// styles it would adopt from the surrounding text.
func (t *Text) replaceTextAt(text string, start, end int, styleRuns *textstyle.Runs) {
	t.ensureStoreCallbacks()
	if !t.IsMultiline() {
		text, start, end = replaceNewLinesWithSpace(text, start, end)
	}

	t.shiftSelectionSide = SelectionSideNone
	if start > end {
		start, end = end, start
	}
	if s, e := t.store.Selection(); text == t.stringValueWithRange(start, end) && s == start && e == end {
		if styleRuns == nil {
			return
		}
	} else {
		t.store.ReplaceText(text, start, end)
		t.contentCache.applyReplaceToLineByteOffsets(&t.store, text, start, end)
	}

	if styleRuns != nil {
		// The edit-follow machinery bleeds the neighboring styles into the
		// inserted span; reset the span before installing the pasted styles.
		runs := t.ensureOverrideStyleRuns()
		runs.Reset(start, start+len(text))
		runs.ApplyAt(styleRuns, start)
		t.resetInsertionStyle()
	} else {
		t.adoptStylesForInsertedText(start, end, text)
	}

	t.resetCachedTextSize()
	t.dispatchValueChanged(false, false)

	t.nextText = ""
	t.nextTextSet = false
}

func (t *Text) setText(text string, selectAll bool) bool {
	t.ensureStoreCallbacks()
	if !t.IsMultiline() {
		text, _, _ = replaceNewLinesWithSpace(text, 0, 0)
	}

	t.shiftSelectionSide = SelectionSideNone

	textChanged := !t.isEqualToStringValue(text)
	if s, e := t.store.Selection(); !textChanged && (!selectAll || s == 0 && e == len(text)) {
		return false
	}
	t.resetInsertionStyle()

	var start, end int
	if selectAll {
		end = len(text)
	}
	// When selectAll is false, the current selection range might be no longer valid.
	// Reset the selection to (0, 0).

	if textChanged {
		if t.textInited || t.hasValueInField() {
			t.store.SetTextAndSelection(text, start, end)
		} else {
			// Reset the text so that the undo history's first item is the initial text.
			t.store.ResetText(text)
			t.store.SetSelection(start, end)
		}
		t.resetCachedTextSize()
		t.dispatchValueChanged(true, false)
	} else {
		t.store.SetSelection(0, len(text))
	}

	// Do not adjust scroll.
	t.prevStart = start
	t.prevEnd = end
	t.nextText = ""
	t.nextTextSet = false
	t.textInited = true

	return true
}

// SetTabWidth sets the distance between tab stops in pixels.
// A non-positive width uses the width of eight spaces in the base font.
func (t *Text) SetTabWidth(tabWidth float64) {
	if t.baseStyle.tabWidth == tabWidth {
		return
	}
	t.baseStyle.tabWidth = tabWidth
	t.resetCachedTextSize()
}

func (t *Text) actualTabWidth(context *guigui.Context) float64 {
	if t.baseStyle.tabWidth > 0 {
		return t.baseStyle.tabWidth
	}
	if t.sizeCache.defaultTabWidth > 0 {
		return t.sizeCache.defaultTabWidth
	}
	face := t.face(context, false)
	const defaultTabSpaces = "        "
	t.sizeCache.defaultTabWidth = text.AdvanceAt(defaultTabSpaces, len(defaultTabSpaces), face.TextFace())
	return t.sizeCache.defaultTabWidth
}

// Scale returns the base text scale.
func (t *Text) Scale() float64 {
	return t.baseStyle.scale()
}

// SetScale sets the base text scale, which ranged scale overrides
// multiply.
func (t *Text) SetScale(scale float64) {
	t.baseStyle.scaleMinus1 = scale - 1
}

// HorizontalAlign returns the horizontal alignment of each visual line.
func (t *Text) HorizontalAlign() HorizontalAlign {
	return HorizontalAlign(t.baseStyle.hAlign)
}

// SetHorizontalAlign sets the horizontal alignment of each visual line.
// The default is [HorizontalAlignStart].
func (t *Text) SetHorizontalAlign(align HorizontalAlign) {
	t.baseStyle.hAlign = textutil.HorizontalAlign(align)
}

// VerticalAlign returns the vertical alignment of the text within its bounds.
func (t *Text) VerticalAlign() VerticalAlign {
	return VerticalAlign(t.baseStyle.vAlign)
}

// SetVerticalAlign sets the vertical alignment of the text within its bounds.
// The default is [VerticalAlignTop].
func (t *Text) SetVerticalAlign(align VerticalAlign) {
	t.baseStyle.vAlign = textutil.VerticalAlign(align)
}

// IsEditable reports whether the user can edit the text.
func (t *Text) IsEditable() bool {
	return t.editable
}

// SetEditable sets whether the user can edit the text.
// Programmatic edits are allowed even when the text is read-only.
func (t *Text) SetEditable(editable bool) {
	if t.editable == editable {
		return
	}

	if editable {
		t.dragState.clearAnchor()
		t.shiftSelectionSide = SelectionSideNone
	} else if t.store.IsFocused() {
		// Blur immediately so Ebitengine's BeforeUpdate hook stops auto-committing
		// pending input into the store before HandlePointingInput runs next tick.
		t.store.Blur()
	}
	t.editable = editable
}

// SetRichTextEditable sets whether pasting applies the ranged styles copied
// along with the text. The default is false: pasting inserts plain text and
// the inserted text adopts the style of the surrounding text.
func (t *Text) SetRichTextEditable(richTextEditable bool) {
	t.richTextEditable = richTextEditable
}

// IsMultiline reports whether the value may span multiple lines. It is always
// false while masking, which is single-line.
func (t *Text) IsMultiline() bool {
	return t.multiline && !t.masking()
}

// SetMultiline sets whether the value may contain line breaks.
// In multiline mode, Enter inserts a line break. In single-line mode
// (the default), Enter commits the value.
func (t *Text) SetMultiline(multiline bool) {
	t.multiline = multiline
}

// WrapMode reports how visual lines wrap when text exceeds the available
// width. The default is [WrapModeNone].
func (t *Text) WrapMode() WrapMode {
	return WrapMode(t.wrapMode)
}

// SetWrapMode selects how visual lines wrap when text exceeds the available
// width. See [WrapMode] for the available modes.
func (t *Text) SetWrapMode(wrapMode WrapMode) {
	t.wrapMode = textutil.WrapMode(wrapMode)
}

// SetCaretBlinking sets whether the caret blinks.
// The default value is true.
func (t *Text) SetCaretBlinking(caretBlinking bool) {
	t.caretStatic = !caretBlinking
}

// SetSelectionVisibleWhenUnfocused sets whether the selection range stays
// drawn while the widget is not focused. The default is false.
func (t *Text) SetSelectionVisibleWhenUnfocused(visible bool) {
	t.selectionVisibleWhenUnfocus = visible
}

// SetEllipsisString sets the suffix shown when a line is truncated to fit
// the available width. An empty string disables truncation. Editable and
// masked text ignore this setting.
func (t *Text) SetEllipsisString(str string) {
	if t.ellipsisString == str {
		return
	}

	t.ellipsisString = str
	t.resetCachedTextSize()
}

// SetMaskRune sets the character drawn in place of each grapheme cluster of the
// value. A non-zero rune masks the text and forces it to a single line; the
// zero value renders it normally.
func (t *Text) SetMaskRune(maskRune rune) {
	if t.maskRune == maskRune {
		return
	}
	t.maskRune = maskRune
	t.resetCachedTextSize()
}

// SetKeepTailingSpace sets whether spaces at the end of a visual line keep
// their advance instead of collapsing.
func (t *Text) SetKeepTailingSpace(keep bool) {
	t.keepTailingSpace = keep
}

// SetFirstLogicalLineInViewport sets the logical line that sits at
// widget-local Y=0. The default 0 means line 0 at the top; virtualizing
// parents set the topmost visible logical line so drawing, hit testing, and
// caret positioning need not walk the document prefix.
func (t *Text) SetFirstLogicalLineInViewport(idx int) {
	t.firstLogicalLineInViewport = max(idx, 0)
}

func (t *Text) fontFamilyID() uint64 {
	return t.baseStyle.fontFamilyID()
}

// ligaturesEnabled reports whether ligatures are enabled. Editable,
// selectable, and masked text disables them so caret positions land on byte
// boundaries.
func (t *Text) ligaturesEnabled() bool {
	return !t.selectable && !t.editable && !t.masking()
}

// forceBoldedBaseStyle returns the base style's overridable properties, with
// the font weight forced to the bold weight when forceBold is set. Ranged
// weight overrides merged on top win over the forced weight.
func (t *Text) forceBoldedBaseStyle(forceBold bool) textstyle.Style {
	s := t.baseStyle.style
	if forceBold {
		s = s.WithVariation(font.TagWght, float32(text.WeightBold))
	}
	return s
}

func (t *Text) faceAttributes(forceBold bool) font.Attributes {
	return t.baseStyle.faceAttributes(t.forceBoldedBaseStyle(forceBold), t.ligaturesEnabled())
}

// face must be called after [Text.Build], as it relies on lastFaceAttributes being set.
func (t *Text) face(context *guigui.Context, forceBold bool) font.Face {
	attrs := t.lastFaceAttributes
	if forceBold {
		attrs = attrs.WithVariation(font.TagWght, float32(text.WeightBold))
	}
	family, _ := t.baseStyle.style.Family()
	return font.NewFace(context, family, attrs)
}

// LineHeight returns the line height in pixels, with the widget scale applied.
func (t *Text) LineHeight() float64 {
	return t.baseStyle.scaledLineHeight()
}

func (t *Text) commit(force bool) {
	t.dispatchValueChanged(true, force)
	t.nextText = ""
	t.nextTextSet = false
}

// Tick implements [guigui.Widget.Tick].
func (t *Text) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	// Fast path: skip Tick entirely for non-selectable, non-editable text
	// that is already initialized and has no pending text update.
	if !t.selectable && !t.editable && t.textInited && !t.nextTextSet {
		return nil
	}

	// Once a text is input, it is regarded as initialized.
	if !t.textInited && t.hasValueInField() {
		t.textInited = true
	}
	if (!t.editable || !context.IsFocused(t)) && t.nextTextSet {
		t.setText(t.nextText, t.nextSelectAll)
		t.nextSelectAll = false
	}

	// Pump the IME composer every tick while focused so a composition the OS
	// reports without a key event is drained and rendered. HandleButtonInput
	// only runs on ticks with key activity, which an IME owning the keyboard
	// suppresses.
	if t.editable && t.store.IsFocused() {
		t.updateIMEComposer(context, widgetBounds)
	}

	// Adjust the scroll offset for cases not covered by HandleButtonInput,
	// such as continuous scrolling during drag selection.
	// TODO: The caret position might be unstable when the text horizontal align is center or right. Fix this.
	if t.selectable || t.editable {
		if dx, dy := t.adjustScrollOffset(context, widgetBounds); dx != 0 || dy != 0 {
			guigui.DispatchEvent(t, textEventScrollDelta, dx, dy)
		}
	}

	return nil
}

// SetPaddingForScrollOffset sets the padding kept between the caret and the
// viewport edges when scrolling the selection into view.
func (t *Text) SetPaddingForScrollOffset(padding guigui.Padding) {
	t.paddingForScrollOffset = padding
}

// CanCut reports whether the text is editable and has a non-empty,
// unmasked selection.
func (t *Text) CanCut() bool {
	if !t.editable {
		return false
	}
	if t.masking() {
		return false
	}
	start, end := t.store.Selection()
	return start != end
}

// CanCopy reports whether the selection is non-empty and unmasked.
func (t *Text) CanCopy() bool {
	if t.masking() {
		return false
	}
	start, end := t.store.Selection()
	return start != end
}

// CanPaste reports whether the text is editable and the clipboard
// contains readable, non-empty text.
func (t *Text) CanPaste() bool {
	if !t.editable {
		return false
	}
	contents, err := clipboardRead()
	if err != nil {
		slog.Error(err.Error())
		return false
	}
	return len(contents.Text) > 0
}

// CanUndo reports whether the text is editable and has an edit to undo.
func (t *Text) CanUndo() bool {
	if !t.editable {
		return false
	}
	return t.store.CanUndo()
}

// CanRedo reports whether the text is editable and has an edit to redo.
func (t *Text) CanRedo() bool {
	if !t.editable {
		return false
	}
	return t.store.CanRedo()
}

// Cut copies the selection to the clipboard and deletes it on success.
// It returns false if the selection is empty, the text is masked, or copying fails.
func (t *Text) Cut() bool {
	if t.masking() {
		return false
	}
	start, end := t.store.Selection()
	if start == end {
		return false
	}
	if !t.copyRangeToClipboard(start, end) {
		return false
	}
	t.replaceTextAtSelection("")
	return true
}

// Copy copies the selection to the clipboard and reports whether it succeeded.
// It returns false for an empty selection or masked text.
func (t *Text) Copy() bool {
	if t.masking() {
		return false
	}
	start, end := t.store.Selection()
	if start == end {
		return false
	}
	return t.copyRangeToClipboard(start, end)
}

// Paste replaces the selection with the clipboard text and reports whether
// the clipboard was read successfully. See [Text.SetRichTextEditable] for
// how copied styles are applied.
func (t *Text) Paste() bool {
	return t.paste(true)
}

// PasteWithoutStyles works like [Text.Paste] but ignores any styles
// copied with the text.
func (t *Text) PasteWithoutStyles() bool {
	return t.paste(false)
}

// paste pastes the clipboard text. withStyles allows applying the ranged
// styles copied along with the text, subject to [Text.canPasteRichText].
func (t *Text) paste(withStyles bool) bool {
	contents, err := clipboardRead()
	if err != nil {
		slog.Error(err.Error())
		return false
	}
	text := string(contents.Text)
	if withStyles && t.canPasteRichText(text) {
		start, end := t.store.Selection()
		t.replaceTextAt(text, start, end, &theRichClipboard.styleRuns)
		return true
	}
	t.replaceTextAtSelection(text)
	return true
}

// Undo reverses the last recorded edit and reports whether an edit was undone.
func (t *Text) Undo() bool {
	if !t.store.CanUndo() {
		return false
	}
	t.ensureStoreCallbacks()
	state, ok := t.store.Undo()
	if !ok {
		return false
	}
	t.restoreRangedState(state)
	t.resetInsertionStyle()
	t.resetCachedTextSize()
	t.dispatchValueChanged(false, false)
	t.nextText = ""
	t.nextTextSet = false
	return true
}

// Redo reapplies the last undone edit and reports whether an edit was redone.
func (t *Text) Redo() bool {
	if !t.store.CanRedo() {
		return false
	}
	state, ok := t.store.Redo()
	if !ok {
		return false
	}
	t.restoreRangedState(state)
	t.resetInsertionStyle()
	t.resetCachedTextSize()
	t.dispatchValueChanged(false, false)
	t.nextText = ""
	t.nextTextSet = false
	return true
}

// ensureStoreCallbacks registers the widget's callbacks on the store once.
func (t *Text) ensureStoreCallbacks() {
	if t.storeCallbacksSet {
		return
	}
	t.store.setRangedStateReadFunc(t.readRangedState)
	t.store.setTextCommittedFunc(t.adoptStylesForInsertedText)
	t.storeCallbacksSet = true
}

// readRangedState reads the current ranged style overrides and hotspot
// ranges into state.
func (t *Text) readRangedState(state *piecetable.RangedState) {
	state.OverrideStyleRuns.CopyFrom(t.ensureOverrideStyleRuns())
	state.HotspotRanges = state.HotspotRanges[:0]
	for _, r := range t.ensureHotspotRanges() {
		state.HotspotRanges = append(state.HotspotRanges, piecetable.TextRange(r))
	}
}

// restoreRangedState reinstalls a snapshot read by [Text.readRangedState],
// replacing the ranged style overrides and the hotspot ranges. A nil state
// leaves them cleared.
func (t *Text) restoreRangedState(state *piecetable.RangedState) {
	if state == nil {
		return
	}
	gen := t.store.Generation()
	t.overrideStyleRuns.CopyFrom(&state.OverrideStyleRuns)
	t.overrideStyleRunsValidGeneration = gen
	t.hotspotRanges = t.hotspotRanges[:0]
	for _, r := range state.HotspotRanges {
		t.hotspotRanges = append(t.hotspotRanges, TextRange(r))
	}
	t.hotspotRangesValidGeneration = gen
}

// SetFontFamily sets the resolved font family used to render the value. A nil
// family renders with the registered face source stack alone.
func (t *Text) SetFontFamily(family *FontFamily) {
	t.baseStyle.style = t.baseStyle.style.WithFamily(family.family())
}

// SetFontSize sets the font size at scale 1. The rendered size is the
// base size multiplied by the scale set via [Text.SetScale].
func (t *Text) SetFontSize(size float64) {
	t.baseStyle.fontSize = size
}

// SetLineHeight sets the line height at scale 1. The rendered line height
// is the base line height multiplied by the scale set via
// [Text.SetScale].
func (t *Text) SetLineHeight(lineHeight float64) {
	if t.baseStyle.lineHeight == lineHeight {
		return
	}
	t.baseStyle.lineHeight = lineHeight
	t.resetCachedTextSize()
}

// SetLineHeightMode sets how a visual line's height responds to the font
// sizes on it.
func (t *Text) SetLineHeightMode(lineHeightMode LineHeightMode) {
	if t.baseStyle.lineHeightMode == textutil.LineHeightMode(lineHeightMode) {
		return
	}
	t.baseStyle.lineHeightMode = textutil.LineHeightMode(lineHeightMode)
	t.resetCachedTextSize()
}

// SetLanguage sets the language used to select the face and its features when
// shaping the value.
func (t *Text) SetLanguage(lang language.Tag) {
	if l, _ := t.baseStyle.style.Lang(); l == lang {
		return
	}
	t.baseStyle.style = t.baseStyle.style.WithLang(lang)
	t.baseStyle.langString = lang.String()
}

// SetTextColor sets the concrete color the value is drawn in.
func (t *Text) SetTextColor(clr color.Color) {
	t.baseStyle.style = t.baseStyle.style.WithColor(clr)
}

// SetSelectionColor sets the concrete color of the selection highlight.
func (t *Text) SetSelectionColor(clr color.Color) {
	t.baseStyle.selectionColor = clr
}

// SetCompositionColors sets the concrete colors of the underlines drawn below
// the inactive and active parts of an IME composition.
func (t *Text) SetCompositionColors(inactive, active color.Color) {
	t.baseStyle.inactiveCompositionColor = inactive
	t.baseStyle.activeCompositionColor = active
}

// SetCaretColor sets the concrete color of the caret.
func (t *Text) SetCaretColor(clr color.Color) {
	t.baseStyle.caretColor = clr
}

// SetSelectionWithSide works like [Text.SetSelection] and records which
// endpoint moves with Shift and the arrow keys. If adjustScroll is false,
// the change does not request scrolling the selection into view.
func (t *Text) SetSelectionWithSide(start, end int, shiftSide SelectionSide, adjustScroll bool) {
	t.setSelection(start, end, shiftSide, adjustScroll)
}

// Generation returns the store's content generation. The generation advances
// on every content mutation, so an unchanged generation means unchanged text.
func (t *Text) Generation() int64 {
	return t.store.Generation()
}

// ShiftSelectionSide returns the selection endpoint moved by Shift and arrow
// keys.
func (t *Text) ShiftSelectionSide() SelectionSide {
	return t.shiftSelectionSide
}

// IsVisuallyEmpty reports whether nothing of the value would be rendered: the
// committed text is empty and no IME composition is in progress.
func (t *Text) IsVisuallyEmpty() bool {
	return !t.store.HasText() && t.store.UncommittedTextLengthInBytes() == 0
}
