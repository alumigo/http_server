package decoder

import (
	"reflect"
	"strconv"
)

type Receiver struct {
	Name string `query:"name"`
	Data []int  `query:"data"`
}

var reflectParsers = map[reflect.Type]func(value any) any{

	reflect.TypeOf(uint32(0)): func(value any) any {

		switch asserted := value.(type) {
		case uint:
			return uint32(asserted)
		case int:
			return uint32(asserted)
		case *int:
			return uint32(*asserted)

		default:
			return uint32(0)
		}

	},
	reflect.TypeOf(0): func(value any) any {

		switch asserted := value.(type) {
		case string:
			value, err := strconv.Atoi(asserted)
			if err == nil {
				return value
			}
		case uint:
			return uint32(asserted)
		case int:
			return uint32(asserted)
		case *int:
			return uint32(*asserted)

		default:
			return uint32(0)
		}

		return value
	},
	reflect.TypeOf(""): func(value any) any {

		if slices, ok := value.([]any); ok {

			if len(slices) > 0 {
				if str, ok := slices[0].(string); ok {
					return str
				}
			}
		}

		return value
	},
}

//
//func TestQueryTag(t *testing.T) {
//
//	tests := []struct {
//		name         string
//		query        string
//		target       *Receiver
//		expect       any
//		error        error
//		compareError bool
//	}{
//		{
//			name:   "success",
//			query:  "data=1&data=2&name=john",
//			target: &Receiver{},
//			expect: &Receiver{
//				Data: []int{1, 2},
//				Name: "john",
//			},
//		},
//	}
//
//	for _, Test := range tests {
//
//		t.Run(Test.name, func(t *testing.T) {
//
//			req := httptest.NewRequest(http.MethodGet, "/data", nil)
//			req.URL.RawQuery = Test.query
//
//			w := httptest.NewRecorder()
//
//			res := w.Result()
//
//			defer assert.NoError(t, res.Body.Close())
//
//			_, err := io.ReadAll(res.Body)
//
//			query := NewQueryTag[*Receiver]([][2]rune{{'[', ']'}}, "query", reflectParsers)
//
//			data, err := query.Decode(req, Test.target)
//
//			if Test.error != nil {
//
//				assert.Error(t, err)
//				assert.IsType(t, Test.error, err)
//
//				if Test.compareError {
//					assert.Equal(t, Test.error, err)
//				}
//
//			} else {
//
//				assert.NoError(t, err)
//				assert.Equal(t, Test.expect, data)
//			}
//		})
//
//	}
//}
