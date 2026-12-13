// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

package basicwidget

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/text/language"

	"github.com/guigui-gui/guigui/textwidget"
)

// TextStyles is a set of ranged style overrides for a [Text] value. The
// zero value is an empty set ready for use. A set built with the Set*
// methods is applied to a widget with [Text.SetOverrideStyles] or
// [Text.SetOverrideStylesInRange]; [Text.ReadOverrideStyles] and
// [Text.ReadOverrideStylesInRange] read a widget's current overrides back.
type TextStyles struct {
	styles textwidget.Styles
}

// SetVariationInRange overrides the OpenType variation axis tag in
// [startInBytes, endInBytes) with value.
func (s *TextStyles) SetVariationInRange(startInBytes, endInBytes int, tag text.Tag, value float32) {
	s.styles.SetVariationInRange(startInBytes, endInBytes, tag, value)
}

// UnsetVariationInRange removes the override of the OpenType variation axis
// tag in [startInBytes, endInBytes).
func (s *TextStyles) UnsetVariationInRange(startInBytes, endInBytes int, tag text.Tag) {
	s.styles.UnsetVariationInRange(startInBytes, endInBytes, tag)
}

// SetFeatureInRange overrides the OpenType feature tag in
// [startInBytes, endInBytes) with value.
func (s *TextStyles) SetFeatureInRange(startInBytes, endInBytes int, tag text.Tag, value uint32) {
	s.styles.SetFeatureInRange(startInBytes, endInBytes, tag, value)
}

// UnsetFeatureInRange removes the override of the OpenType feature tag in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetFeatureInRange(startInBytes, endInBytes int, tag text.Tag) {
	s.styles.UnsetFeatureInRange(startInBytes, endInBytes, tag)
}

// SetWeightInRange overrides the font weight in [startInBytes, endInBytes)
// by setting the wght variation axis.
func (s *TextStyles) SetWeightInRange(startInBytes, endInBytes int, weight text.Weight) {
	s.styles.SetWeightInRange(startInBytes, endInBytes, weight)
}

// UnsetWeightInRange removes the font weight override in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetWeightInRange(startInBytes, endInBytes int) {
	s.styles.UnsetWeightInRange(startInBytes, endInBytes)
}

// SetFontFamilyInRange overrides the font family in
// [startInBytes, endInBytes). A nil family renders the range with the
// registered face source stack alone.
func (s *TextStyles) SetFontFamilyInRange(startInBytes, endInBytes int, family *FontFamily) {
	s.styles.SetFontFamilyInRange(startInBytes, endInBytes, (*textwidget.FontFamily)(family))
}

// UnsetFontFamilyInRange removes the font family override in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetFontFamilyInRange(startInBytes, endInBytes int) {
	s.styles.UnsetFontFamilyInRange(startInBytes, endInBytes)
}

// SetItalicInRange overrides the italic face selection in
// [startInBytes, endInBytes).
func (s *TextStyles) SetItalicInRange(startInBytes, endInBytes int, italic bool) {
	s.styles.SetItalicInRange(startInBytes, endInBytes, italic)
}

// UnsetItalicInRange removes the italic override in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetItalicInRange(startInBytes, endInBytes int) {
	s.styles.UnsetItalicInRange(startInBytes, endInBytes)
}

// SetScaleInRange overrides the multiplier of the font size in
// [startInBytes, endInBytes). scale must be positive.
func (s *TextStyles) SetScaleInRange(startInBytes, endInBytes int, scale float64) {
	s.styles.SetScaleInRange(startInBytes, endInBytes, scale)
}

// UnsetScaleInRange removes the font size multiplier override in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetScaleInRange(startInBytes, endInBytes int) {
	s.styles.UnsetScaleInRange(startInBytes, endInBytes)
}

// SetLangInRange overrides the language used for rendering in
// [startInBytes, endInBytes).
func (s *TextStyles) SetLangInRange(startInBytes, endInBytes int, lang language.Tag) {
	s.styles.SetLangInRange(startInBytes, endInBytes, lang)
}

// UnsetLangInRange removes the language override in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetLangInRange(startInBytes, endInBytes int) {
	s.styles.UnsetLangInRange(startInBytes, endInBytes)
}

// SetColorInRange overrides the text color in [startInBytes, endInBytes).
func (s *TextStyles) SetColorInRange(startInBytes, endInBytes int, clr color.Color) {
	s.styles.SetColorInRange(startInBytes, endInBytes, clr)
}

// UnsetColorInRange removes the text color override in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetColorInRange(startInBytes, endInBytes int) {
	s.styles.UnsetColorInRange(startInBytes, endInBytes)
}

// SetBackgroundColorInRange overrides the background color in
// [startInBytes, endInBytes).
func (s *TextStyles) SetBackgroundColorInRange(startInBytes, endInBytes int, clr color.Color) {
	s.styles.SetBackgroundColorInRange(startInBytes, endInBytes, clr)
}

// UnsetBackgroundColorInRange removes the background color override in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetBackgroundColorInRange(startInBytes, endInBytes int) {
	s.styles.UnsetBackgroundColorInRange(startInBytes, endInBytes)
}

// SetUnderlineInRange overrides whether an underline is drawn in
// [startInBytes, endInBytes).
func (s *TextStyles) SetUnderlineInRange(startInBytes, endInBytes int, underline bool) {
	s.styles.SetUnderlineInRange(startInBytes, endInBytes, underline)
}

// UnsetUnderlineInRange removes the underline override in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetUnderlineInRange(startInBytes, endInBytes int) {
	s.styles.UnsetUnderlineInRange(startInBytes, endInBytes)
}

// SetStrikethroughInRange overrides whether a strikethrough is drawn in
// [startInBytes, endInBytes).
func (s *TextStyles) SetStrikethroughInRange(startInBytes, endInBytes int, strikethrough bool) {
	s.styles.SetStrikethroughInRange(startInBytes, endInBytes, strikethrough)
}

// UnsetStrikethroughInRange removes the strikethrough override in
// [startInBytes, endInBytes).
func (s *TextStyles) UnsetStrikethroughInRange(startInBytes, endInBytes int) {
	s.styles.UnsetStrikethroughInRange(startInBytes, endInBytes)
}

// ResetStylesInRange removes all style overrides in
// [startInBytes, endInBytes).
func (s *TextStyles) ResetStylesInRange(startInBytes, endInBytes int) {
	s.styles.ResetStylesInRange(startInBytes, endInBytes)
}

// VariationInRange returns the value of the OpenType variation axis tag
// every byte of [startInBytes, endInBytes) takes and whether the value is
// uniform. A byte with an override of the axis takes the override's value;
// every other byte takes fallback. An empty range is uniform with fallback.
func (s *TextStyles) VariationInRange(startInBytes, endInBytes int, tag text.Tag, fallback float32) (value float32, uniform bool) {
	return s.styles.VariationInRange(startInBytes, endInBytes, tag, fallback)
}

// WeightInRange returns the font weight every byte of
// [startInBytes, endInBytes) takes and whether the weight is uniform. A byte
// with a wght variation override takes the override's value; every other
// byte takes fallback. An empty range is uniform with fallback.
func (s *TextStyles) WeightInRange(startInBytes, endInBytes int, fallback text.Weight) (weight text.Weight, uniform bool) {
	return s.styles.WeightInRange(startInBytes, endInBytes, fallback)
}

// ItalicInRange returns the italic state every byte of
// [startInBytes, endInBytes) takes and whether the state is uniform. A byte
// with an italic override takes the override's value; every other byte takes
// fallback. An empty range is uniform with fallback.
func (s *TextStyles) ItalicInRange(startInBytes, endInBytes int, fallback bool) (italic, uniform bool) {
	return s.styles.ItalicInRange(startInBytes, endInBytes, fallback)
}

// ScaleInRange returns the font size multiplier every byte of
// [startInBytes, endInBytes) takes and whether the multiplier is uniform. A
// byte with a scale override takes the override's value; every other byte
// takes fallback. An empty range is uniform with fallback.
func (s *TextStyles) ScaleInRange(startInBytes, endInBytes int, fallback float64) (scale float64, uniform bool) {
	return s.styles.ScaleInRange(startInBytes, endInBytes, fallback)
}

// ColorInRange returns the text color every byte of
// [startInBytes, endInBytes) takes and whether the color is uniform. A byte
// with a color override takes the override's value; every other byte takes
// fallback. An empty range is uniform with fallback.
func (s *TextStyles) ColorInRange(startInBytes, endInBytes int, fallback color.Color) (clr color.Color, uniform bool) {
	return s.styles.ColorInRange(startInBytes, endInBytes, fallback)
}

// UnderlineInRange returns the underline state every byte of
// [startInBytes, endInBytes) takes and whether the state is uniform. A byte
// with an underline override takes the override's value; every other byte
// takes fallback. An empty range is uniform with fallback.
func (s *TextStyles) UnderlineInRange(startInBytes, endInBytes int, fallback bool) (underline, uniform bool) {
	return s.styles.UnderlineInRange(startInBytes, endInBytes, fallback)
}

// StrikethroughInRange returns the strikethrough state every byte of
// [startInBytes, endInBytes) takes and whether the state is uniform. A byte
// with a strikethrough override takes the override's value; every other byte
// takes fallback. An empty range is uniform with fallback.
func (s *TextStyles) StrikethroughInRange(startInBytes, endInBytes int, fallback bool) (strikethrough, uniform bool) {
	return s.styles.StrikethroughInRange(startInBytes, endInBytes, fallback)
}
