// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

package basicwidget

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/text/language"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/textwidget"
)

// TextStyle is a set of text style properties where each property is
// individually set or unset. The zero value has every property unset.
// A TextStyle carries a widget's base style through [Text.ReadBaseStyle]
// and [Text.SetBaseStyle], and an effective style through
// [Text.ReadEffectiveStyleAt].
type TextStyle struct {
	s textwidget.Style
}

// writeStateKey writes the style's properties into w.
func (s *TextStyle) writeStateKey(w *guigui.StateKeyWriter) {
	w.WriteUint64(s.s.Hash())
}

// equals reports whether s and other have the same properties set to the
// same values.
func (s *TextStyle) equals(other *TextStyle) bool {
	return s.s.Equal(&other.s)
}

// SetFontFamily sets the font family. A nil family renders with the
// registered face source stack alone.
func (s *TextStyle) SetFontFamily(family *FontFamily) {
	s.s.SetFontFamily((*textwidget.FontFamily)(family))
}

// UnsetFontFamily unsets the font family.
func (s *TextStyle) UnsetFontFamily() {
	s.s.UnsetFontFamily()
}

// FontFamily returns the font family and whether it is set.
func (s *TextStyle) FontFamily() (*FontFamily, bool) {
	family, ok := s.s.FontFamily()
	return (*FontFamily)(family), ok
}

// SetItalic sets the italic face selection.
func (s *TextStyle) SetItalic(italic bool) {
	s.s.SetItalic(italic)
}

// UnsetItalic unsets the italic face selection.
func (s *TextStyle) UnsetItalic() {
	s.s.UnsetItalic()
}

// Italic returns the italic face selection and whether it is set.
func (s *TextStyle) Italic() (italic, ok bool) {
	return s.s.Italic()
}

// SetWeight sets the font weight by setting the wght variation axis.
func (s *TextStyle) SetWeight(weight text.Weight) {
	s.s.SetWeight(weight)
}

// UnsetWeight unsets the font weight by unsetting the wght variation axis.
func (s *TextStyle) UnsetWeight() {
	s.s.UnsetWeight()
}

// Weight returns the font weight, the value of the wght variation axis, and
// whether it is set.
func (s *TextStyle) Weight() (text.Weight, bool) {
	return s.s.Weight()
}

// SetBold sets the font weight to the bold or the medium weight by setting
// the wght variation axis. Use [TextStyle.UnsetWeight] to unset the weight
// and [TextStyle.Weight] to read it back.
func (s *TextStyle) SetBold(bold bool) {
	s.s.SetBold(bold)
}

// SetVariation sets the OpenType variation axis tag to value.
func (s *TextStyle) SetVariation(tag text.Tag, value float32) {
	s.s.SetVariation(tag, value)
}

// UnsetVariation unsets the OpenType variation axis tag.
func (s *TextStyle) UnsetVariation(tag text.Tag) {
	s.s.UnsetVariation(tag)
}

// Variation returns the value of the OpenType variation axis tag and whether
// it is set.
func (s *TextStyle) Variation(tag text.Tag) (float32, bool) {
	return s.s.Variation(tag)
}

// SetFeature sets the OpenType feature tag to value.
func (s *TextStyle) SetFeature(tag text.Tag, value uint32) {
	s.s.SetFeature(tag, value)
}

// UnsetFeature unsets the OpenType feature tag.
func (s *TextStyle) UnsetFeature(tag text.Tag) {
	s.s.UnsetFeature(tag)
}

// Feature returns the value of the OpenType feature tag and whether it is
// set.
func (s *TextStyle) Feature(tag text.Tag) (uint32, bool) {
	return s.s.Feature(tag)
}

// SetTabular sets whether the digits are rendered with a uniform advance by
// setting the tnum OpenType feature.
func (s *TextStyle) SetTabular(tabular bool) {
	s.s.SetTabular(tabular)
}

// UnsetTabular unsets whether the digits are rendered with a uniform advance
// by unsetting the tnum OpenType feature.
func (s *TextStyle) UnsetTabular() {
	s.s.UnsetTabular()
}

// Tabular returns whether the digits are rendered with a uniform advance, the
// value of the tnum OpenType feature, and whether it is set.
func (s *TextStyle) Tabular() (tabular, ok bool) {
	return s.s.Tabular()
}

// SetScale sets the multiplier of the font size. scale must be positive.
func (s *TextStyle) SetScale(scale float64) {
	s.s.SetScale(scale)
}

// UnsetScale unsets the multiplier of the font size.
func (s *TextStyle) UnsetScale() {
	s.s.UnsetScale()
}

// Scale returns the multiplier of the font size and whether it is set.
func (s *TextStyle) Scale() (float64, bool) {
	return s.s.Scale()
}

// SetLanguage sets the language used for rendering.
func (s *TextStyle) SetLanguage(lang language.Tag) {
	s.s.SetLanguage(lang)
}

// Deprecated: Use [TextStyle.SetLanguage] instead.
func (s *TextStyle) SetLang(lang language.Tag) {
	s.SetLanguage(lang)
}

// UnsetLang unsets the language used for rendering.
func (s *TextStyle) UnsetLang() {
	s.s.UnsetLang()
}

// Lang returns the language used for rendering and whether it is set.
func (s *TextStyle) Lang() (language.Tag, bool) {
	return s.s.Lang()
}

// SetColor sets the text color.
func (s *TextStyle) SetColor(clr color.Color) {
	s.s.SetColor(clr)
}

// UnsetColor unsets the text color.
func (s *TextStyle) UnsetColor() {
	s.s.UnsetColor()
}

// Color returns the text color and whether it is set.
func (s *TextStyle) Color() (color.Color, bool) {
	return s.s.Color()
}

// SetBackgroundColor sets the background color.
func (s *TextStyle) SetBackgroundColor(clr color.Color) {
	s.s.SetBackgroundColor(clr)
}

// UnsetBackgroundColor unsets the background color.
func (s *TextStyle) UnsetBackgroundColor() {
	s.s.UnsetBackgroundColor()
}

// BackgroundColor returns the background color and whether it is set.
func (s *TextStyle) BackgroundColor() (color.Color, bool) {
	return s.s.BackgroundColor()
}

// SetUnderline sets whether an underline is drawn.
func (s *TextStyle) SetUnderline(underline bool) {
	s.s.SetUnderline(underline)
}

// UnsetUnderline unsets whether an underline is drawn.
func (s *TextStyle) UnsetUnderline() {
	s.s.UnsetUnderline()
}

// Underline returns whether an underline is drawn and whether the property
// is set.
func (s *TextStyle) Underline() (underline, ok bool) {
	return s.s.Underline()
}

// SetStrikethrough sets whether a strikethrough is drawn.
func (s *TextStyle) SetStrikethrough(strikethrough bool) {
	s.s.SetStrikethrough(strikethrough)
}

// UnsetStrikethrough unsets whether a strikethrough is drawn.
func (s *TextStyle) UnsetStrikethrough() {
	s.s.UnsetStrikethrough()
}

// Strikethrough returns whether a strikethrough is drawn and whether the
// property is set.
func (s *TextStyle) Strikethrough() (strikethrough, ok bool) {
	return s.s.Strikethrough()
}
