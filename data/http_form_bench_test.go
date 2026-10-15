package data

import (
	"net/url"
	"runtime"
	"testing"
	"time"
)

func BenchmarkHttpForm(b *testing.B) {

	tests := []struct {
		name    string
		affixes [][2]rune
		param   url.Values
		result  map[string]any
	}{
		{
			name: "simple",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			param: url.Values{
				"name":    []string{"john"},
				"address": []string{"street example"},
			},
			result: map[string]any{
				"name":    []any{"john"},
				"address": []any{"street example"},
			},
		},
		{
			name: "key",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			param: url.Values{
				"name":            []string{"john"},
				"address[home]":   []string{"home address"},
				"address[office]": []string{"office address"},
			},
			result: map[string]any{
				"name": []any{"john"},
				"address": map[string]any{
					"home":   []any{"home address"},
					"office": []any{"office address"},
				},
			},
		},
		{
			name: "key bracket values",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			param: url.Values{
				"name": []string{"john"},
				"phone[]": []string{
					"081",
					"082",
					"083",
				},
			},
			result: map[string]any{
				"name": []any{"john"},
				"phone": []any{
					"081",
					"082",
					"083",
				},
			},
		},
		{
			name: "key ordered bracket values",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			param: url.Values{
				"name": []string{"john"},
				"postcode[0]": []string{
					"081",
					"082",
				},
				"postcode[1]": []string{
					"083",
					"084",
				},
			},
			result: map[string]any{
				"name": []any{"john"},
				"postcode": []any{
					"081",
					"082",
					"083",
					"084",
				},
			},
		},
		{
			name: "key ordered nested bracket values",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			param: url.Values{
				"name": []string{"john"},
				"postcode[0][0]": []string{
					"081",
					"082",
				},
				"postcode[1][1]": []string{
					"083",
					"084",
				},
			},
			result: map[string]any{
				"name": []any{"john"},
				"postcode": []any{
					[]any{
						"081",
						"082",
					},
					[]any{
						"083",
						"084",
					},
				},
			},
		},
		{
			name: "asymmetric key",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			param: url.Values{
				"name": []string{"john"},
				"postcode[A]": []string{
					"071",
					"072",
				},
				"postcode[0]": []string{
					"081",
					"082",
				},
				"postcode[1]": []string{
					"083",
					"084",
				},
			},
			result: map[string]any{
				"name": []any{"john"},
				"postcode": map[string]any{
					"A": []any{
						"071",
						"072",
					},
					"0": []any{
						"081",
						"082",
					},
					"1": []any{
						"083",
						"084",
					},
				},
			},
		},
	}

	for _, tt := range tests {

		b.Run(tt.name, func(t *testing.B) {

			runtime.GC()
			t.ReportAllocs()
			t.ResetTimer()

			for i := 0; i < t.N; i++ {

				NewHttpFrom2Map(NewHttpAffixes(tt.affixes), UrlValue(tt.param))
			}

			t.StopTimer()
			t.ReportMetric(float64(t.N)/(float64(t.Elapsed())/float64(time.Second)), "iter/sec")
		})
	}

}
