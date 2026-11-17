// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Guigui Authors

// Native Android bindings in purego require cgo.
//go:build cgo

package locale

import (
	"errors"
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

var androidSystemPropertyGet = sync.OnceValues(func() (func(string, *byte) int32, error) {
	library, err := purego.Dlopen("libc.so", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return nil, fmt.Errorf("locale: failed to load libc: %w", err)
	}
	symbol, err := purego.Dlsym(library, "__system_property_get")
	if err != nil {
		return nil, errors.Join(fmt.Errorf("locale: failed to find __system_property_get: %w", err), purego.Dlclose(library))
	}
	var get func(string, *byte) int32
	purego.RegisterFunc(&get, symbol)
	// The library stays loaded for the lifetime of the function binding.
	return get, nil
})

func locales() ([]string, error) {
	get, err := androidSystemPropertyGet()
	if err != nil {
		return nil, err
	}
	properties := make(map[string]string)
	for _, key := range []string{
		"persist.sys.locale",
		"persist.sys.language",
		"persist.sys.country",
		"ro.product.locale",
		"ro.product.locale.language",
		"ro.product.locale.region",
	} {
		var value [92]byte // PROP_VALUE_MAX includes the terminating null.
		if n := get(key, &value[0]); n > 0 && n < int32(len(value)) {
			properties[key] = string(value[:n])
		}
	}
	if locale := localeFromAndroidProperties(properties); locale != "" {
		return []string{locale}, nil
	}
	return nil, nil
}
