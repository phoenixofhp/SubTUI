package ui

//go:generate go -C ../../tools/keymapgen run . -out ../../internal/ui/keymap_data.go

import (
	"strings"

	"github.com/MattiaPun/SubTUI/v2/internal/api"
)

var (
	layoutTables    map[string]map[rune]rune
	autoLayoutTable map[rune]rune
)

func init() {
	layoutTables = make(map[string]map[rune]rune, len(keyLayoutSpecs))
	for code, spec := range keyLayoutSpecs {
		from := []rune(spec.from)
		to := []rune(spec.to)
		if len(from) != len(to) {
			panic("keymap: mismatched layout table for " + code)
		}

		table := make(map[rune]rune, len(from))
		for i, r := range from {
			table[r] = to[i]
		}
		layoutTables[code] = table
	}

	autoLayoutTable = make(map[rune]rune)
	for _, code := range keyLayoutOrder {
		for r, mapped := range layoutTables[code] {
			if _, exists := autoLayoutTable[r]; !exists {
				autoLayoutTable[r] = mapped
			}
		}
	}
}

// normalizeKey translates a key from a non-Latin keyboard layout to the
// equivalent key on a US QWERTY layout using the configured keyboard_layout.
func normalizeKey(key string) string {
	return normalizeKeyForLayout(key, api.AppConfig.App.KeyboardLayout)
}

func normalizeKeyForLayout(key, layout string) string {
	table := keyLayoutTable(layout)
	if len(table) == 0 {
		return key
	}

	const altPrefix = "alt+"
	if strings.HasPrefix(key, altPrefix) {
		return altPrefix + translateKey(key[len(altPrefix):], table)
	}
	return translateKey(key, table)
}

func keyLayoutTable(layout string) map[rune]rune {
	name := strings.ToLower(strings.TrimSpace(layout))
	switch name {
	case "", "auto":
		return autoLayoutTable
	case "off", "none", "us", "en":
		return nil
	}

	if code, ok := keyLayoutAliases[name]; ok {
		return layoutTables[code]
	}
	for code, spec := range keyLayoutSpecs {
		if strings.EqualFold(spec.name, name) {
			return layoutTables[code]
		}
	}
	return autoLayoutTable
}

func translateKey(key string, table map[rune]rune) string {
	for _, r := range key {
		if _, ok := table[r]; !ok {
			continue
		}

		var out strings.Builder
		out.Grow(len(key))
		for _, keyRune := range key {
			if mapped, ok := table[keyRune]; ok {
				out.WriteRune(mapped)
			} else {
				out.WriteRune(keyRune)
			}
		}
		return out.String()
	}
	return key
}
