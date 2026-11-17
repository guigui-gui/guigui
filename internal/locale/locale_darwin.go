// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2024 The Guigui Authors

package locale

import (
	"fmt"
	"runtime"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func locales() ([]string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Foundation stays loaded for the lifetime of its Objective-C classes.
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
		return nil, fmt.Errorf("locale: failed to load Foundation: %w", err)
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("release"))

	languages := objc.ID(objc.GetClass("NSLocale")).Send(objc.RegisterName("preferredLanguages"))
	count := objc.Send[uint](languages, objc.RegisterName("count"))
	result := make([]string, 0, count)
	objectAtIndex := objc.RegisterName("objectAtIndex:")
	utf8String := objc.RegisterName("UTF8String")
	for i := range count {
		language := languages.Send(objectAtIndex, i)
		result = append(result, objc.Send[string](language, utf8String))
	}
	return result, nil
}
