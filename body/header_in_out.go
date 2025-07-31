package body

import (
	"github.com/aeralia/http_server/header"
	"github.com/aeralia/http_server/io"
	"net/http"
)

type HeaderInOut[Data any] struct {
	*header.StdHeaderContainer[http.Header]
	*io.StdInOut[Data]
}

func NewHeaderInOut[Data any](
	data Data,
	h http.Header,
) *HeaderInOut[Data] {

	return &HeaderInOut[Data]{
		StdHeaderContainer: header.NewStdHeaderContainer(h),
		StdInOut:           io.NewStdInOut(data),
	}
}
