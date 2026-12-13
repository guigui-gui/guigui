// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

package textwidget

import (
	"hash/fnv"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/text/language"

	"github.com/guigui-gui/guigui/textwidget/internal/font"
	"github.com/guigui-gui/guigui/textwidget/internal/textstyle"
)

// Style is a set of text style properties where each property is
// individually set or unset. The zero value has every property unset.
// A Style carries a widget's base style through [Text.ReadBaseStyle]
// and [Text.SetBaseStyle], and an effective style through
// [Text.ReadEffectiveStyleAt].
type Style struct {
	s textstyle.Style
}

// Hash returns a hash of the style's properties for use within this process.
func (s *Style) Hash() uint64 {
	if s.s.IsZero() {
		return 0
	}
	w := styleHashWriter{
		h: fnv.New64a(),
	}
	s.s.WriteStateKey(&w)
	return w.h.Sum64()
}

// Equal reports whether s and other have the same properties set to the
// same values.
func (s *Style) Equal(other *Style) bool {
	return s.s.Equal(other.s)
}

// SetFontFamily sets the font family. A nil family renders with the
// registered face source stack alone.
func (s *Style) SetFontFamily(family *FontFamily) {
	s.s = s.s.WithFamily(family.family())
}

// UnsetFontFamily unsets the font family.
func (s *Style) UnsetFontFamily() {
	s.s = s.s.WithoutFamily()
}

// FontFamily returns the font family and whether it is set.
func (s *Style) FontFamily() (*FontFamily, bool) {
	f, ok := s.s.Family()
	if !ok || f == nil {
		return nil, ok
	}
	return &FontFamily{
		f: f,
	}, true
}

// SetItalic sets the italic face selection.
func (s *Style) SetItalic(italic bool) {
	s.s = s.s.WithItalic(italic)
}

// UnsetItalic unsets the italic face selection.
func (s *Style) UnsetItalic() {
	s.s = s.s.WithoutItalic()
}

// Italic returns the italic face selection and whether it is set.
func (s *Style) Italic() (italic, ok bool) {
	return s.s.Italic()
}

// SetWeight sets the font weight by setting the wght variation axis.
func (s *Style) SetWeight(weight text.Weight) {
	s.s = s.s.WithVariation(font.TagWght, float32(weight))
}

// UnsetWeight unsets the font weight by unsetting the wght variation axis.
func (s *Style) UnsetWeight() {
	s.s = s.s.WithoutVariation(font.TagWght)
}

// Weight returns the font weight, the value of the wght variation axis, and
// whether it is set.
func (s *Style) Weight() (text.Weight, bool) {
	v, ok := s.s.Variation(font.TagWght)
	return text.Weight(v), ok
}

// SetBold sets the font weight to the bold or the medium weight by setting
// the wght variation axis. Use [Style.UnsetWeight] to unset the weight
// and [Style.Weight] to read it back.
func (s *Style) SetBold(bold bool) {
	weight := text.WeightMedium
	if bold {
		weight = text.WeightBold
	}
	s.s = s.s.WithVariation(font.TagWght, float32(weight))
}

// SetVariation sets the OpenType variation axis tag to value.
func (s *Style) SetVariation(tag text.Tag, value float32) {
	s.s = s.s.WithVariation(tag, value)
}

// UnsetVariation unsets the OpenType variation axis tag.
func (s *Style) UnsetVariation(tag text.Tag) {
	s.s = s.s.WithoutVariation(tag)
}

// Variation returns the value of the OpenType variation axis tag and whether
// it is set.
func (s *Style) Variation(tag text.Tag) (float32, bool) {
	return s.s.Variation(tag)
}

// SetFeature sets the OpenType feature tag to value.
func (s *Style) SetFeature(tag text.Tag, value uint32) {
	s.s = s.s.WithFeature(tag, value)
}

// UnsetFeature unsets the OpenType feature tag.
func (s *Style) UnsetFeature(tag text.Tag) {
	s.s = s.s.WithoutFeature(tag)
}

// Feature returns the value of the OpenType feature tag and whether it is
// set.
func (s *Style) Feature(tag text.Tag) (uint32, bool) {
	return s.s.Feature(tag)
}

// SetTabular sets whether the digits are rendered with a uniform advance by
// setting the tnum OpenType feature.
func (s *Style) SetTabular(tabular bool) {
	var value uint32
	if tabular {
		value = 1
	}
	s.s = s.s.WithFeature(font.TagTnum, value)
}

// UnsetTabular unsets whether the digits are rendered with a uniform advance
// by unsetting the tnum OpenType feature.
func (s *Style) UnsetTabular() {
	s.s = s.s.WithoutFeature(font.TagTnum)
}

// Tabular returns whether the digits are rendered with a uniform advance, the
// value of the tnum OpenType feature, and whether it is set.
func (s *Style) Tabular() (tabular, ok bool) {
	v, ok := s.s.Feature(font.TagTnum)
	return v != 0, ok
}

// SetScale sets the multiplier of the font size. scale must be positive.
func (s *Style) SetScale(scale float64) {
	s.s = s.s.WithScale(scale)
}

// UnsetScale unsets the multiplier of the font size.
func (s *Style) UnsetScale() {
	s.s = s.s.WithoutScale()
}

// Scale returns the multiplier of the font size and whether it is set.
func (s *Style) Scale() (float64, bool) {
	return s.s.Scale()
}

// SetLanguage sets the language used for rendering.
func (s *Style) SetLanguage(lang language.Tag) {
	s.s = s.s.WithLang(lang)
}

// UnsetLang unsets the language used for rendering.
func (s *Style) UnsetLang() {
	s.s = s.s.WithoutLang()
}

// Lang returns the language used for rendering and whether it is set.
func (s *Style) Lang() (language.Tag, bool) {
	return s.s.Lang()
}

// SetColor sets the text color.
func (s *Style) SetColor(clr color.Color) {
	s.s = s.s.WithColor(clr)
}

// UnsetColor unsets the text color.
func (s *Style) UnsetColor() {
	s.s = s.s.WithoutColor()
}

// Color returns the text color and whether it is set.
func (s *Style) Color() (color.Color, bool) {
	return s.s.Color()
}

// SetBackgroundColor sets the background color.
func (s *Style) SetBackgroundColor(clr color.Color) {
	s.s = s.s.WithBackgroundColor(clr)
}

// UnsetBackgroundColor unsets the background color.
func (s *Style) UnsetBackgroundColor() {
	s.s = s.s.WithoutBackgroundColor()
}

// BackgroundColor returns the background color and whether it is set.
func (s *Style) BackgroundColor() (color.Color, bool) {
	return s.s.BackgroundColor()
}

// SetUnderline sets whether an underline is drawn.
func (s *Style) SetUnderline(underline bool) {
	s.s = s.s.WithUnderline(underline)
}

// UnsetUnderline unsets whether an underline is drawn.
func (s *Style) UnsetUnderline() {
	s.s = s.s.WithoutUnderline()
}

// Underline returns whether an underline is drawn and whether the property
// is set.
func (s *Style) Underline() (underline, ok bool) {
	return s.s.Underline()
}

// SetStrikethrough sets whether a strikethrough is drawn.
func (s *Style) SetStrikethrough(strikethrough bool) {
	s.s = s.s.WithStrikethrough(strikethrough)
}

// UnsetStrikethrough unsets whether a strikethrough is drawn.
func (s *Style) UnsetStrikethrough() {
	s.s = s.s.WithoutStrikethrough()
}

// Strikethrough returns whether a strikethrough is drawn and whether the
// property is set.
func (s *Style) Strikethrough() (strikethrough, ok bool) {
	return s.s.Strikethrough()
}
