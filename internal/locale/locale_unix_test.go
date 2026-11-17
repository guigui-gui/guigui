// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

//go:build (!android || !cgo) && !darwin && !js && !windows

package locale_test

import (
	"slices"
	"testing"

	"golang.org/x/text/language"

	"github.com/guigui-gui/guigui/internal/locale"
)

func TestLocales(t *testing.T) {
	for _, tc := range []struct {
		name      string
		all       string
		messages  string
		lang      string
		languages string
		want      []language.Tag
	}{
		{
			name:     "LC_ALL",
			all:      "ja_JP.UTF-8",
			messages: "de_DE.UTF-8",
			lang:     "en_US.UTF-8",
			want:     []language.Tag{language.MustParse("ja-JP")},
		},
		{
			name:     "LC_MESSAGES",
			messages: "de_DE.UTF-8",
			lang:     "en_US.UTF-8",
			want:     []language.Tag{language.MustParse("de-DE")},
		},
		{
			name: "LANG",
			lang: "en_US.UTF-8",
			want: []language.Tag{language.AmericanEnglish},
		},
		{
			name:      "LANGUAGE",
			all:       "en_US.UTF-8",
			languages: "zh_TW.UTF-8:ja_JP:en-US",
			want:      []language.Tag{language.MustParse("zh-TW"), language.MustParse("ja-JP"), language.AmericanEnglish},
		},
		{
			name:      "C",
			all:       "C",
			languages: "ja_JP",
		},
		{
			name:      "POSIX",
			lang:      "POSIX",
			languages: "ja_JP",
		},
		{
			name: "unset",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LC_ALL", tc.all)
			t.Setenv("LC_MESSAGES", tc.messages)
			t.Setenv("LANG", tc.lang)
			t.Setenv("LANGUAGE", tc.languages)
			got, err := locale.Locales()
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("Locales() = %v, want %v", got, tc.want)
			}
		})
	}
}
