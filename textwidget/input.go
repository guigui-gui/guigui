// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

package textwidget

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/guigui-gui/guigui/internal/inputrepeat"
)

func isKeyRepeating(key ebiten.Key) bool {
	return inputrepeat.IsKeyRepeating(key)
}

// doubleClickLimitInTicks returns the maximum number of ticks between two
// clicks that count as a double click.
func doubleClickLimitInTicks() int {
	return ebiten.TPS() / 2
}
