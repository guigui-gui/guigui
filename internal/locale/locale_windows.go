// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

package locale

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var kernel32 = windows.NewLazySystemDLL("kernel32.dll")

func locales() ([]string, error) {
	var lastErr error
	for _, name := range []string{"GetUserDefaultLocaleName", "GetSystemDefaultLocaleName"} {
		proc := kernel32.NewProc(name)
		if err := proc.Find(); err != nil {
			lastErr = err
			continue
		}
		var buffer [85]uint16 // LOCALE_NAME_MAX_LENGTH includes the terminating null.
		n, _, err := proc.Call(uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
		if n != 0 {
			return []string{windows.UTF16ToString(buffer[:])}, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("locale: cannot determine Windows locale: %w", lastErr)
}
