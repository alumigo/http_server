package data

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHttpAffixPrefixMatch(t *testing.T) {

	tests := []struct {
		name         string
		affixes      [][2]rune
		paramKey     string
		paramSources map[string][]any
		expect       HttpAffixesResult
	}{
		{
			name: "simple",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			paramSources: map[string][]any{
				"name":    {"john"},
				"address": {"street example"},
			},
			paramKey: "name",
			expect: HttpAffixesResult{
				Slices: []any{
					"john",
				},
			},
		},
		{
			name: "simple with affix",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			paramSources: map[string][]any{
				"[name]":    {"john"},
				"[address]": {"street example"},
			},
			paramKey: "name",
			expect: HttpAffixesResult{
				Slices: []any{
					"john",
				},
			},
		},
		{
			name: "nested",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			paramSources: map[string][]any{
				"address[home]":   {"home address"},
				"address[office]": {"office address"},
			},
			paramKey: "address",
			expect: HttpAffixesResult{
				Map: map[string][]any{
					"[home]":   {"home address"},
					"[office]": {"office address"},
				},
			},
		},
		{
			name: "not match",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			paramSources: map[string][]any{
				"address[home]":   {"home address"},
				"address[office]": {"office address"},
			},
			paramKey: "address2",
			expect:   HttpAffixesResult{},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			{
				affix := NewHttpAffixes(tt.affixes)
				result := affix.Match(tt.paramKey, tt.paramSources)

				assert.Equal(t, tt.expect, result)
			}

		})
	}
}

func TestHttpAffixPrefixExtracts(t *testing.T) {

	tests := []struct {
		name         string
		affixes      [][2]rune
		paramSources map[string][]any
		expect       []string
	}{
		{
			name: "simple",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			paramSources: map[string][]any{
				"name":    {"john"},
				"address": {"street example"},
			},
			expect: []string{
				"name",
				"address",
			},
		},

		{
			name: "empty",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			paramSources: map[string][]any{
				"[]": {"john"},
			},
			expect: []string{
				"",
			},
		},
		{
			name: "brackets",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			paramSources: map[string][]any{
				"[name]":    {"john"},
				"[address]": {"street example"},
			},
			expect: []string{
				"name",
				"address",
			},
		},
		{
			name: "nested brackets",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			paramSources: map[string][]any{
				"a[name]":    {"john"},
				"a[address]": {"street example"},
			},
			expect: []string{
				"a",
			},
		},
		{
			name: "nested all brackets",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			paramSources: map[string][]any{
				"[a][name]":    {"john"},
				"[a][address]": {"street example"},
			},
			expect: []string{
				"a",
			},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			{
				affix := NewHttpAffixes(tt.affixes)
				results := affix.Prefixes(tt.paramSources)

				sort.SliceStable(results, func(i, j int) bool {
					return results[i] < results[j]
				})
				sort.SliceStable(tt.expect, func(i, j int) bool {
					return tt.expect[i] < tt.expect[j]
				})

				assert.Equal(t, tt.expect, results)
			}

		})
	}
}

func TestHttpAffixPrefixExtract(t *testing.T) {

	tests := []struct {
		name          string
		affixes       [2]string
		paramKey      string
		expectCurrent string
		expectNext    string
		expectOk      bool
	}{
		{
			name: "without brackets",
			affixes: [2]string{
				"[", "]",
			},
			paramKey:      "name",
			expectCurrent: "name",
			expectNext:    "",
			expectOk:      true,
		},
		{
			name: "with brackets",
			affixes: [2]string{
				"[", "]",
			},
			paramKey:      "[name]",
			expectCurrent: "name",
			expectNext:    "",
			expectOk:      true,
		},

		{
			name: "empty bracket",
			affixes: [2]string{
				"[", "]",
			},
			paramKey:      "[]",
			expectCurrent: "",
			expectNext:    "",
			expectOk:      true,
		},
		{
			name: "key with empty brackets",
			affixes: [2]string{
				"[", "]",
			},
			paramKey:      "name[]",
			expectCurrent: "name",
			expectNext:    "[]",
			expectOk:      true,
		},
		{
			name: "nested brackets",
			affixes: [2]string{
				"[", "]",
			},
			paramKey:      "name[first]",
			expectCurrent: "name",
			expectNext:    "[first]",
			expectOk:      true,
		},
		{
			name: "nested all brackets",
			affixes: [2]string{
				"[", "]",
			},
			paramKey:      "[name][first]",
			expectCurrent: "name",
			expectNext:    "[first]",
			expectOk:      true,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			affix := NewHttpAffixes(nil)
			current, next := affix.Prefix(tt.paramKey, tt.affixes)

			assert.Equal(t, tt.expectCurrent, current)
			assert.Equal(t, tt.expectNext, next)
			//assert.Equal(t, tt.expectOk, ok)

		})
	}
}
