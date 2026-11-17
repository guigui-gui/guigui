// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

package locale

import (
	"errors"
	"syscall/js"
)

func locales() ([]string, error) {
	navigator := js.Global().Get("navigator")
	if navigator.Type() != js.TypeObject {
		return nil, errors.New("locale: navigator is unavailable")
	}
	languages := navigator.Get("languages")
	if languages.Type() != js.TypeObject {
		return nil, errors.New("locale: navigator.languages is unavailable")
	}
	locales := make([]string, languages.Length())
	for i := range locales {
		locales[i] = languages.Index(i).String()
	}
	return locales, nil
}
