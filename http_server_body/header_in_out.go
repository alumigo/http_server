package http_server_body

import (
	"github.com/aeralia/http_server/http_server_header"
	"github.com/aeralia/http_server/io"
	"net/http"
)

type HeaderInOut[Data any] struct {
	*http_server_header.StdHeaderContainer[http.Header]
	*io.StdInOut[Data]
}

func NewHeaderInOut[Data any](
	data Data,
	h http.Header,
) *HeaderInOut[Data] {

	return &HeaderInOut[Data]{
		StdHeaderContainer: http_server_header.NewStdHeaderContainer(h),
		StdInOut:           io.NewStdInOut(data),
	}
}
