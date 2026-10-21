package decoder

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alumigo/container"
	"github.com/stretchr/testify/assert"
)

func TestQueryCompatibility(t *testing.T) {

	var _ Decoder[func(container.MapGetValue) error] = NewQueryDefault()
}

func TestQuery(t *testing.T) {

	tests := []struct {
		name         string
		query        string
		target       any
		expect       any
		error        error
		compareError bool
	}{
		{
			name:  "simple",
			query: "data=1&data=2&name=john",
			expect: map[string]any{
				"data": []any{"1", "2"},
				"name": []any{"john"},
			},
		},
		{
			name:  "key value",
			query: "value=1&slice=2&slice=3&name[first]=john&name[last]=doe",
			expect: map[string]any{
				"value": []any{"1"},
				"slice": []any{"2", "3"},
				"name": map[string]any{
					"first": []any{"john"},
					"last":  []any{"doe"},
				},
			},
		},
	}

	for _, Test := range tests {

		t.Run(Test.name, func(t *testing.T) {

			req := httptest.NewRequest(http.MethodGet, "/data", nil)
			req.URL.RawQuery = Test.query

			w := httptest.NewRecorder()

			res := w.Result()

			defer assert.NoError(t, res.Body.Close())

			_, err := io.ReadAll(res.Body)

			query := NewQueryDefault()

			var data any
			_, err = query.Decode(req, func(value container.MapGetValue) error {
				data = value.GetAny()
				return nil
			})
			assert.NoError(t, err)

			if Test.error != nil {

				assert.Error(t, err)
				assert.IsType(t, Test.error, err)

				if Test.compareError {
					assert.Equal(t, Test.error, err)
				}

			} else {

				assert.NoError(t, err)
				assert.Equal(t, Test.expect, data)
			}
		})

	}
}
