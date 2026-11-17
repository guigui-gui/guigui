// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

//go:build (!android || !cgo) && !darwin && !js && !windows

package locale

import (
	"os"
	"strings"
)

func locales() ([]string, error) {
	var locale string
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if locale = os.Getenv(key); locale != "" {
			break
		}
	}
	if locale == "C" || locale == "POSIX" {
		return nil, nil
	}
	if languages := os.Getenv("LANGUAGE"); languages != "" {
		locale = languages
	}
	if locale == "" {
		return nil, nil
	}
	locales := strings.Split(locale, ":")
	for i, locale := range locales {
		locale, _, _ = strings.Cut(locale, ".")
		locales[i] = strings.ReplaceAll(locale, "_", "-")
	}
	return locales, nil
}
