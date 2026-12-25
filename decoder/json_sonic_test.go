package decoder

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alumigo/container"
	"github.com/stretchr/testify/assert"
)

func TestJsonSonicCompatibility(t *testing.T) {

	var _ Decoder[func(container.GetAny) error] = NewJsonSonicDefault()
}

func TestJsonSonic(t *testing.T) {

	tests := []struct {
		name        string
		json        string
		target      any
		expectValue map[string]any
		expectOk    map[string]bool
	}{
		{
			name: "simple",
			json: `{
				"data": ["1", "2"],
				"name": ["john"]
			}`,
			expectValue: map[string]any{
				"data": []any{"1", "2"},
				"name": []any{"john"},
			},
			expectOk: map[string]bool{
				"aaa": false,
				"bbb": false,
			},
		},
	}

	for _, Test := range tests {

		t.Run(Test.name, func(t *testing.T) {

			instance := NewJsonSonicDefault()

			req := httptest.NewRequest("POST", "/", strings.NewReader(Test.json))

			var getter container.GetAny
			{
				_, err := instance.Decode(
					req,
					func(value container.GetAny) error {
						getter = value
						return nil
					},
				)
				assert.NoError(t, err)
			}

			for k, v := range Test.expectValue {

				result, ok, err := getter.(container.MapGetValue).GetItemAny(k)
				assert.NoError(t, err)
				assert.True(t, ok)
				assert.Equal(t, v, result.(container.GetAny).GetAny())

			}
			for k, v := range Test.expectOk {

				_, ok, err := getter.(container.MapGetValue).GetItemAny(k)
				assert.NoError(t, err)
				assert.Equal(t, v, ok)

			}
		})

	}
}
