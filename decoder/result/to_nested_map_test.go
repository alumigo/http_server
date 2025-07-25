package result

import (
	"github.com/stretchr/testify/assert"
	"net/url"
	"testing"
)

func TestNestedMap(t *testing.T) {

	tests := []struct {
		name        string
		paramPrefix string
		paramSuffix string
		param       url.Values
		result      map[string]any
	}{
		{
			name:        "simple",
			paramPrefix: "[",
			paramSuffix: "]",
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
			name:        "key",
			paramPrefix: "[",
			paramSuffix: "]",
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
			name:        "key bracket values",
			paramPrefix: "[",
			paramSuffix: "]",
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
			name:        "key ordered bracket values",
			paramPrefix: "[",
			paramSuffix: "]",
			param: url.Values{
				"name": []string{"john"},
				"postcode[1]": []string{
					"083",
					"084",
				},
				"postcode[0]": []string{
					"081",
					"082",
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
			name:        "key ordered with empty bracket values",
			paramPrefix: "[",
			paramSuffix: "]",
			param: url.Values{
				"name": []string{"john"},
				"postcode[1]": []string{
					"083",
					"084",
				},
				"postcode[]": []string{
					"081A",
					"082A",
				},
				"postcode[2]": []string{
					"081",
					"082",
				},
			},
			result: map[string]any{
				"name": []any{"john"},
				"postcode": []any{
					"081A",
					"082A",
					"083",
					"084",
					"081",
					"082",
				},
			},
		},
		{
			name:        "key ordered nested bracket values",
			paramPrefix: "[",
			paramSuffix: "]",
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
			name:        "asymmetric key",
			paramPrefix: "[",
			paramSuffix: "]",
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

		t.Run(tt.name, func(t *testing.T) {

			value := FormToMap([]rune(tt.paramPrefix), []rune(tt.paramSuffix), UrlValue(tt.param))

			assert.Equal(t, tt.result, value)

		})
	}
}

func TestNestedMap2(t *testing.T) {

	tests := []struct {
		name        string
		paramPrefix string
		paramSuffix string
		param       url.Values
		result      map[string]any
	}{
		{
			name:        "simple",
			paramPrefix: "[",
			paramSuffix: "]",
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
			name:        "key",
			paramPrefix: "[",
			paramSuffix: "]",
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
			name:        "key bracket values",
			paramPrefix: "[",
			paramSuffix: "]",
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
			name:        "key ordered bracket values",
			paramPrefix: "[",
			paramSuffix: "]",
			param: url.Values{
				"name": []string{"john"},
				"postcode[1]": []string{
					"083",
					"084",
				},
				"postcode[0]": []string{
					"081",
					"082",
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
			name:        "key ordered with empty bracket values",
			paramPrefix: "[",
			paramSuffix: "]",
			param: url.Values{
				"name": []string{"john"},
				"postcode[1]": []string{
					"083",
					"084",
				},
				"postcode[]": []string{
					"081A",
					"082A",
				},
				"postcode[2]": []string{
					"081",
					"082",
				},
			},
			result: map[string]any{
				"name": []any{"john"},
				"postcode": []any{
					"081A",
					"082A",
					"083",
					"084",
					"081",
					"082",
				},
			},
		},
		{
			name:        "key ordered nested bracket values",
			paramPrefix: "[",
			paramSuffix: "]",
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
			name:        "asymmetric key",
			paramPrefix: "[",
			paramSuffix: "]",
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

		t.Run(tt.name, func(t *testing.T) {

			value := FormToMap2([]rune(tt.paramPrefix), []rune(tt.paramSuffix), UrlValue(tt.param))

			assert.Equal(t, tt.result, value)

		})
	}
}
