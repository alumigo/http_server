package decoder

//
//import (
//	"net/http"
//	"net/http/httptest"
//	"testing"
//	"time"
//)
//
//func BenchRequest() *http.Request {
//	reqs := httptest.NewRequest(http.MethodGet, "/data", nil)
//	reqs.URL.RawQuery = "data=1&data=2&name=john"
//	return reqs
//}
//
//var req = BenchRequest()
//var queryBind = NewQueryBind[*ReceiverBind]([][2]rune{{'[', ']'}}, Parsables())
//var queryTag = NewQueryTag[*Receiver]([][2]rune{{'[', ']'}}, "query", reflectParsers)
//
//func BenchmarkQueryBind(b *testing.B) {
//
//	b.ReportAllocs()
//
//	for i := 0; i < b.N; i++ {
//		queryBind.Decode(req, &ReceiverBind{})
//	}
//
//	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
//}
//
//func BenchmarkQueryTag(b *testing.B) {
//
//	b.ReportAllocs()
//
//	for i := 0; i < b.N; i++ {
//		queryTag.Decode(req, &Receiver{})
//	}
//
//	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
//
//}
