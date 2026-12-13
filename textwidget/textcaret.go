// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

package textwidget

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/guigui-gui/guigui"
	"github.com/guigui-gui/guigui/textwidget/internal/textutil"
)

func textCaretWidth(context *guigui.Context) int {
	return int(math.Ceil(2 * context.Scale()))
}

type textCaret struct {
	guigui.DefaultWidget

	text *Text

	counter   int
	prevAlpha float64
	prevPos   textutil.TextPosition
	prevOK    bool

	mask *ebiten.Image
}

func (t *textCaret) resetCounter() {
	t.counter = 0
}

func (t *textCaret) Tick(context *guigui.Context, widgetBounds *guigui.WidgetBounds) error {
	pos, ok := t.text.caretPosition(context, t.text.widgetBoundsRect)
	if t.prevPos != pos {
		t.resetCounter()
	}
	t.prevPos = pos
	t.prevOK = ok

	t.counter++
	if a := t.alpha(context); t.prevAlpha != a {
		t.prevAlpha = a
		guigui.RequestRedraw(t)
	}
	return nil
}

func (t *textCaret) alpha(context *guigui.Context) float64 {
	// prevOK reflects the current tick: Tick refreshes it before alpha
	// is called, and Draw runs after Tick in the same tick.
	if !t.prevOK {
		return 0
	}
	s, e, ok := t.text.selectionToDraw(context)
	if !ok {
		return 0
	}
	if s != e {
		return 0
	}
	if t.text.caretStatic {
		return 1
	}
	offset := ebiten.TPS() / 2
	if t.counter <= offset {
		return 1
	}
	interval := ebiten.TPS()
	c := (t.counter - offset) % interval
	if c < interval/5 {
		return 1 - float64(c)/float64(interval/5)
	}
	if c < interval*2/5 {
		return 0
	}
	if c < interval*3/5 {
		return float64(c-interval*2/5) / float64(interval/5)
	}
	return 1
}

func (t *textCaret) Draw(context *guigui.Context, widgetBounds *guigui.WidgetBounds, dst *ebiten.Image) {
	alpha := t.alpha(context)
	if alpha == 0 {
		return
	}
	b := widgetBounds.Bounds()
	if b.Empty() {
		return
	}
	w := textCaretWidth(context)
	region := t.text.widgetBoundsRect
	region.Min.X -= w
	region.Max.X += w
	if !b.In(region) {
		return
	}
	t.drawCaret(dst, b, t.text.baseStyle.caretColor, alpha)
}

func (t *textCaret) drawCaret(dst *ebiten.Image, bounds image.Rectangle, clr color.Color, alpha float64) {
	radius := min(bounds.Dx(), bounds.Dy()) / 2
	if radius == 0 || clr == nil {
		return
	}
	// Stretch only the middle of the mask so the rounded ends keep their
	// shape when the caret moves between lines of different heights.
	if t.mask == nil || t.mask.Bounds().Size() != image.Pt(bounds.Dx(), 3*radius) {
		t.mask = newCaretMask(bounds.Dx(), radius)
	}
	var op ebiten.DrawImageOptions
	op.ColorScale.ScaleWithColor(clr)
	op.ColorScale.ScaleAlpha(float32(alpha))
	drawPart := func(srcY, dstY, height int) {
		src := t.mask.SubImage(image.Rect(0, srcY, bounds.Dx(), srcY+radius)).(*ebiten.Image)
		op.GeoM.Reset()
		op.GeoM.Scale(1, float64(height)/float64(radius))
		op.GeoM.Translate(float64(bounds.Min.X), float64(dstY))
		dst.DrawImage(src, &op)
	}
	drawPart(0, bounds.Min.Y, radius)
	drawPart(radius, bounds.Min.Y+radius, bounds.Dy()-2*radius)
	drawPart(2*radius, bounds.Max.Y-radius, radius)
}

func newCaretMask(width, radius int) *ebiten.Image {
	mask := ebiten.NewImage(width, 3*radius)
	w, h, r := float32(width), float32(3*radius), float32(radius)
	var path vector.Path
	path.MoveTo(r, 0)
	path.LineTo(w-r, 0)
	path.ArcTo(w, 0, w, r, r)
	path.LineTo(w, h-r)
	path.ArcTo(w, h, w-r, h, r)
	path.LineTo(r, h)
	path.ArcTo(0, h, 0, h-r, r)
	path.LineTo(0, r)
	path.ArcTo(0, 0, r, 0, r)
	path.Close()

	var op vector.DrawPathOptions
	op.AntiAlias = true
	vector.FillPath(mask, &path, nil, &op)
	return mask
}
