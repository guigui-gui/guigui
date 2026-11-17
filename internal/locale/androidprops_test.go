// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

package locale_test

import (
	"testing"

	"github.com/guigui-gui/guigui/internal/locale"
)

func TestLocaleFromAndroidProperties(t *testing.T) {
	properties := map[string]string{
		"persist.sys.locale":         "zh-Hant-TW",
		"persist.sys.language":       "ja",
		"persist.sys.country":        "JP",
		"ro.product.locale":          "fr-CA",
		"ro.product.locale.language": "en",
		"ro.product.locale.region":   "GB",
	}
	for _, tc := range []struct {
		remove string
		want   string
	}{
		{
			want: "zh-Hant-TW",
		},
		{
			remove: "persist.sys.locale",
			want:   "ja-JP",
		},
		{
			remove: "persist.sys.country",
			want:   "ja",
		},
		{
			remove: "persist.sys.language",
			want:   "fr-CA",
		},
		{
			remove: "ro.product.locale",
			want:   "en-GB",
		},
		{
			remove: "ro.product.locale.region",
			want:   "en",
		},
		{
			remove: "ro.product.locale.language",
		},
	} {
		delete(properties, tc.remove)
		if got := locale.LocaleFromAndroidProperties(properties); got != tc.want {
			t.Errorf("after removing %q: got %q, want %q", tc.remove, got, tc.want)
		}
	}
}
