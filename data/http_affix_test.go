package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHttpSplit(t *testing.T) {

	tests := []struct {
		name    string
		affixes [][2]rune
		param   string
		expect  []string
	}{
		{
			name: "simple",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},

			param:  "postcode",
			expect: []string{"postcode"},
		},
		{
			name: "simple with key",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},

			param:  "postcode[1]",
			expect: []string{"postcode", "1"},
		},
		{
			name: "with key, and naked key",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},

			param:  "postcode[1]abc",
			expect: []string{"postcode", "1", "abc"},
		},
		{
			name: "with blank key",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},

			param:  "postcode[]",
			expect: []string{"postcode", ""},
		},
		{
			name: "postcode[1][data]",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},

			param:  "postcode[1][data]",
			expect: []string{"postcode", "1", "data"},
		},
		{
			name: "[postcode][1][data]",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},

			param:  "[postcode][1][data]",
			expect: []string{"postcode", "1", "data"},
		},
		{
			name: "[postcode]1[data]",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},

			param:  "[postcode]1[data]",
			expect: []string{"postcode", "1", "data"},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			{
				affix := NewHttpAffixes(tt.affixes...)
				result := affix.Split(tt.param)

				assert.Equal(t, tt.expect, result)
			}

		})
	}
}
