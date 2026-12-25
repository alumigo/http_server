package decoder

import (
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alumigo/container"
)

func BenchmarkJsonSonic(b *testing.B) {

	json := `{
				"data": ["1", "2"],
				"name": ["john"]
			}`

	instance := NewJsonSonicDefault()

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		var getter container.GetAny
		req := httptest.NewRequest("POST", "/", strings.NewReader(json))

		_, _ = instance.Decode(
			req,
			func(value container.GetAny) error {
				getter = value
				return nil
			},
		)
		_, _, _ = getter.(container.MapGetValue).GetItemAny("data")
		_, _, _ = getter.(container.MapGetValue).GetItemAny("name")

	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}
