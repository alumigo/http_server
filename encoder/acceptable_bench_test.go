package encoder

import (
	"net/http"
	"runtime"
	"testing"
	"time"

	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

func BenchmarkAcceptable(b *testing.B) {

	acceptable := NewAcceptable[map[string]any](
		NewTestAcceptableEncoder[map[string]any]("header", component.Header, []contenttype.MediaType{content_type.All}),
		NewTestAcceptableEncoder[map[string]any]("body", component.Body, []contenttype.MediaType{content_type.JsonUtf8}),
		NewTestAcceptableEncoder[map[string]any]("body", component.Body, []contenttype.MediaType{content_type.YamlUtf8}),
		NewTestAcceptableEncoder[map[string]any]("body", component.Body, []contenttype.MediaType{content_type.HtmlUtf8}),
	)
	requests := []*http.Request{}

	{
		request := &http.Request{}
		request.Header = make(http.Header)
		request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		requests = append(requests, request)
	}
	{
		request := &http.Request{}
		request.Header = make(http.Header)
		request.Header.Set("Accept", "application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		requests = append(requests, request)
	}
	{
		request := &http.Request{}
		request.Header = make(http.Header)
		request.Header.Set("Accept", "text/html,application/xml;q=0.9,*/*;q=0.8")
		requests = append(requests, request)
	}
	{
		request := &http.Request{}
		request.Header = make(http.Header)
		request.Header.Set("Accept", "*/*")
		requests = append(requests, request)
	}

	mod := len(requests) - 1

	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {

		_, err := acceptable.Get(requests[i%mod])
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(b.N)/(float64(b.Elapsed())/float64(time.Second)), "iter/sec")
}
