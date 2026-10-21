package data

import (
	"net/url"
	"testing"

	"github.com/alumigo/container"
	"github.com/gookit/goutil/jsonutil"
	"github.com/stretchr/testify/assert"
)

func TestNestedMap(t *testing.T) {

	tests := []struct {
		name        string
		affixes     [][2]rune
		paramSuffix string
		param       url.Values
		result      map[string]any
		resultFn    func(container.GetAny)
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
			resultFn: func(get container.GetAny) {

				{
					result, ok, err := container.GetItem(get, "name")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, []any{"john"}, result.GetAny())
				}
				{
					result, ok, err := container.GetItem(get, "address")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, []any{"street example"}, result.GetAny())
				}
				{
					assert.Equal(t, map[string]any{
						"name":    []any{"john"},
						"address": []any{"street example"},
					}, get.GetAny())
				}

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
			resultFn: func(get container.GetAny) {

				{
					result, ok, err := container.GetItem(get, "name")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, []any{"john"}, result.GetAny())
				}
				{
					result, ok, err := container.GetItemKeys(get, "address", "home")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, []any{"home address"}, result.GetAny())
				}
				{
					result, ok, err := container.GetItemKeys(get, "address", "office")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, []any{"office address"}, result.GetAny())
				}
				{
					result, ok, err := container.GetItem(get, "address")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, map[string]any{
						"home":   []any{"home address"},
						"office": []any{"office address"},
					}, result.GetAny())
				}
				{
					assert.Equal(t, map[string]any{
						"name": []any{"john"},
						"address": map[string]any{
							"home":   []any{"home address"},
							"office": []any{"office address"},
						},
					}, get.GetAny())
				}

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
				"phone": map[string]any{
					"": []any{
						"081",
						"082",
						"083",
					},
				},
			},
			resultFn: func(get container.GetAny) {

				{
					result, ok, err := container.GetItem(get, "name")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, []any{"john"}, result.GetAny())
				}
				{
					result, ok, err := get.(container.MapGetAny).GetItemAny("phone")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t,
						map[string]any{
							"": []any{
								"081",
								"082",
								"083",
							},
						},
						result.(container.GetAny).GetAny(),
					)

					{
						result1, ok1, err1 := result.(container.MapGetAny).GetItemAny("")
						assert.True(t, ok1)
						assert.NoError(t, err1)
						assert.Equal(t,
							[]any{
								"081",
								"082",
								"083",
							},
							result1.(container.MapGetValue).GetAny(),
						)

						{
							result2, ok2, err2 := result1.(container.MapGetValue).GetItemAny("0")
							assert.True(t, ok2)
							assert.NoError(t, err2)
							assert.Equal(t, "081", result2)
						}
						{
							result2, ok2, err2 := result1.(container.MapGetValue).GetItemAny("1")
							assert.True(t, ok2)
							assert.NoError(t, err2)
							assert.Equal(t, "082", result2)
						}
						{
							result2, ok2, err2 := result1.(container.MapGetValue).GetItemAny("2")
							assert.True(t, ok2)
							assert.NoError(t, err2)
							assert.Equal(t, "083", result2)
						}
					}
				}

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
				"postcode": map[string]any{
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
			resultFn: func(get container.GetAny) {
				{
					result, ok, err := container.GetItem(get, "name")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, []any{"john"}, result.GetAny())
				}
				{
					result, ok, err := container.GetItem(get, "postcode")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, map[string]any{
						"0": []any{"081", "082"},
						"1": []any{"083", "084"},
					}, result.GetAny())
				}
			},
		},
		{
			name: "key ordered with empty bracket values",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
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
				"postcode": map[string]any{
					"":  []any{"081A", "082A"},
					"1": []any{"083", "084"},
					"2": []any{"081", "082"},
				},
			},
			resultFn: func(get container.GetAny) {
				{
					result, ok, err := container.GetItem(get, "name")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, []any{"john"}, result.GetAny())
				}
				{
					result, ok, err := container.GetItem(get, "postcode")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, map[string]any{
						"":  []any{"081A", "082A"},
						"1": []any{"083", "084"},
						"2": []any{"081", "082"},
					}, result.GetAny())
				}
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
				"postcode": map[string]any{
					"0": map[string]any{
						"0": []any{"081", "082"},
					},
					"1": map[string]any{
						"1": []any{"083", "084"},
					},
				},
			},
			resultFn: func(get container.GetAny) {
				{
					result, ok, err := container.GetItem(get, "name")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, []any{"john"}, result.GetAny())
				}
				{
					result, ok, err := container.GetItem(get, "postcode")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, map[string]any{
						"0": map[string]any{
							"0": []any{"081", "082"},
						},
						"1": map[string]any{
							"1": []any{"083", "084"},
						},
					}, result.GetAny())
				}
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
					"A": []any{"071", "072"},
					"0": []any{"081", "082"},
					"1": []any{"083", "084"},
				},
			},
			resultFn: func(get container.GetAny) {
				{
					result, ok, err := container.GetItem(get, "name")
					assert.True(t, ok)
					assert.NoError(t, err)
					all := result.GetAny()
					assert.Equal(t, []any{"john"}, all)
				}
				{
					result, ok, err := container.GetItem(get, "postcode")
					assert.True(t, ok)
					assert.NoError(t, err)
					assert.Equal(t, map[string]any{
						"A": []any{"071", "072"},
						"0": []any{"081", "082"},
						"1": []any{"083", "084"},
					}, result.GetAny())
				}
			},
		},
		{
			name: "all keyless",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			param: url.Values{
				"name": []string{"john"},
				"postcode[][A]": []string{
					"071",
					"072",
				},
				"postcode[][B]": []string{
					"081",
					"082",
				},
				"postcode[][C]": []string{
					"083",
					"084",
				},
			},
			result: map[string]any{
				"name": []any{"john"},
				"postcode": map[string]any{
					"": map[string]any{
						"A": []any{"071", "072"},
						"B": []any{"081", "082"},
						"C": []any{"083", "084"},
					},
				},
			},
			resultFn: func(get container.GetAny) {
				{
					result, ok, err := container.GetItem(get, "name")
					assert.True(t, ok)
					assert.NoError(t, err)
					all := result.GetAny()
					assert.Equal(t, []any{"john"}, all)
				}
				{
					result, ok, err := container.GetItem(get, "postcode")
					assert.True(t, ok)
					assert.NoError(t, err)
					value := result.GetAny()
					assert.Equal(t, map[string]any{
						"": map[string]any{
							"A": []any{"071", "072"},
							"B": []any{"081", "082"},
							"C": []any{"083", "084"},
						},
					}, value)
				}
			},
		},
		{
			name: "mixed key and without, without first",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			param: url.Values{
				"postcode": []string{"john"},
				"postcode[A]": []string{
					"071",
					"072",
				},
			},
			result: map[string]any{
				"postcode": []any{"john"},
			},
		},
		{
			name: "mixed key and without, with first",
			affixes: [][2]rune{
				{
					'[', ']',
				},
			},
			param: url.Values{
				"postcode[A]": []string{
					"071",
					"072",
				},
				"postcode": []string{"john"},
			},
			result: map[string]any{
				"postcode": map[string]any{
					"A": []any{
						"071",
						"072",
					},
				},
			},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			{
				value := NewHttpFrom2Map(NewHttpAffixes(tt.affixes), UrlValue(tt.param))
				result := value.GetAny()
				expect := tt.result
				assert.Equal(t, expect, result)
				jexpect, _ := jsonutil.Encode(expect)
				jresult, _ := jsonutil.Encode(result)

				_ = jexpect
				_ = jresult

				if tt.resultFn != nil {
					tt.resultFn(value)
				}

				for k, v := range value.IterateAny {

					assert.Equal(t, v.(container.GetAny).GetAny(), tt.result[k.(string)])
				}

			}

		})
	}
}
