// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2024 The Guigui Authors

package basicwidget

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/textwidget"
)

// UnicodeRange is an inclusive range of code points.
type UnicodeRange struct {
	Min rune
	Max rune
}

type FaceSourceEntry struct {
	FaceSource    *text.GoTextFaceSource
	UnicodeRanges []UnicodeRange
}

// FontFamilyOptions controls how a [FontFamily] resolves glyphs.
type FontFamilyOptions struct {
	// DisableFallback restricts rendering to the FontFamily's own entries,
	// skipping the fallback stack.
	DisableFallback bool
}

// FontFamily is an immutable ordered list of [FaceSourceEntry] values,
// optionally followed by the registered fallback stack. Size, weight,
// language, and OpenType features are not part of a FontFamily; they are
// applied at render time.
type FontFamily textwidget.FontFamily

// FaceSourceEntryPriority orders providers registered with
// [RegisterFaceSourceEntries]; a higher value resolves earlier.
type FaceSourceEntryPriority int

const (
	FaceSourceEntryPriorityLow    = FaceSourceEntryPriority(textwidget.FaceSourceEntryPriorityLow)
	FaceSourceEntryPriorityNormal = FaceSourceEntryPriority(textwidget.FaceSourceEntryPriorityNormal)
	FaceSourceEntryPriorityHigh   = FaceSourceEntryPriority(textwidget.FaceSourceEntryPriorityHigh)
)

// NewFontFamily returns a FontFamily that renders using entries. A nil opts is
// treated the same as the zero [FontFamilyOptions].
func NewFontFamily(entries []FaceSourceEntry, opts *FontFamilyOptions) *FontFamily {
	return (*FontFamily)(textwidget.NewFontFamily(toFontFaceSourceEntries(entries), (*textwidget.FontFamilyOptions)(opts)))
}

// DefaultFaceSourceEntry returns the entry for the bundled default face.
func DefaultFaceSourceEntry() FaceSourceEntry {
	return fromFontFaceSourceEntry(textwidget.DefaultFaceSourceEntry())
}

// FaceSourceEntryAdder collects face source entries for the fallback
// resolution stack.
type FaceSourceEntryAdder textwidget.FaceSourceEntryAdder

// Add adds entry to the fallback resolution stack at the adder's current
// priority, which is [FaceSourceEntryPriorityNormal] until changed by
// SetPriority.
func (a *FaceSourceEntryAdder) Add(entry FaceSourceEntry) {
	(*textwidget.FaceSourceEntryAdder)(a).Add(toFontFaceSourceEntry(entry))
}

// SetPriority sets the priority applied to entries added afterward. A higher
// priority resolves earlier; entries of equal priority resolve in the order
// they are added.
func (a *FaceSourceEntryAdder) SetPriority(priority FaceSourceEntryPriority) {
	(*textwidget.FaceSourceEntryAdder)(a).SetPriority(textwidget.FaceSourceEntryPriority(priority))
}

// RegisterFaceSourceEntries registers add as a contributor to the fallback
// resolution stack. add adds its face source entries through the provided
// [FaceSourceEntryAdder].
func RegisterFaceSourceEntries(add func(*guigui.Context, *FaceSourceEntryAdder)) {
	textwidget.RegisterFaceSourceEntries(func(context *guigui.Context, a *textwidget.FaceSourceEntryAdder) {
		add(context, (*FaceSourceEntryAdder)(a))
	})
}

func toFontFaceSourceEntries(entries []FaceSourceEntry) []textwidget.FaceSourceEntry {
	if entries == nil {
		return nil
	}
	result := make([]textwidget.FaceSourceEntry, len(entries))
	for i, e := range entries {
		result[i] = toFontFaceSourceEntry(e)
	}
	return result
}

func toFontFaceSourceEntry(e FaceSourceEntry) textwidget.FaceSourceEntry {
	var ranges []textwidget.UnicodeRange
	if e.UnicodeRanges != nil {
		ranges = make([]textwidget.UnicodeRange, len(e.UnicodeRanges))
		for i, r := range e.UnicodeRanges {
			ranges[i] = textwidget.UnicodeRange(r)
		}
	}
	return textwidget.FaceSourceEntry{
		FaceSource:    e.FaceSource,
		UnicodeRanges: ranges,
	}
}

func fromFontFaceSourceEntry(e textwidget.FaceSourceEntry) FaceSourceEntry {
	var ranges []UnicodeRange
	if e.UnicodeRanges != nil {
		ranges = make([]UnicodeRange, len(e.UnicodeRanges))
		for i, r := range e.UnicodeRanges {
			ranges[i] = UnicodeRange(r)
		}
	}
	return FaceSourceEntry{
		FaceSource:    e.FaceSource,
		UnicodeRanges: ranges,
	}
}
