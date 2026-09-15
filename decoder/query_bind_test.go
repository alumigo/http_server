package decoder

//
//import (
//	"github.com/stretchr/testify/assert"
//	"io"
//	"net/http"
//	"net/http/httptest"
//	"testing"
//)
//
//func Parsables() []conversion.Parsable {
//
//	parsables := &[]conversion.Parsable{
//		&conversion.SlicesFirst[string]{},
//		&conversion.NumberFromString[uint32]{},
//		&conversion.NumberFromString[int]{},
//		conversion.NewSlices[int](&conversion.Parses[int]{
//			&conversion.NumberFromString[int]{},
//		}),
//	}
//
//	return *parsables
//}
//
//type ReceiverBind struct {
//	Name string
//	Data []int
//}
//
//func (r *ReceiverBind) Request(parsed *parsed.Parsed) error {
//
//	binder.Var(&r.Name).Query("name").Bind(parsed)
//	binder.Var(&r.Data).Query("data").Bind(parsed)
//
//	return nil
//}
//
//func TestQueryBind(t *testing.T) {
//
//	tests := []struct {
//		name         string
//		query        string
//		target       *ReceiverBind
//		expect       any
//		error        error
//		compareError bool
//	}{
//		{
//			name:   "success",
//			query:  "data=1&data=2&name=john",
//			target: &ReceiverBind{},
//			expect: &ReceiverBind{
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
//			query := NewQueryBind[*ReceiverBind]([][2]rune{{'[', ']'}}, Parsables())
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
