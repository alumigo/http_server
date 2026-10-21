package request

import (
	"net/http"

	"github.com/alumigo/http_server/decoder"
)

type ComposeFromTyped[Req any] interface {
	ComposeHandlerT[Req]
}

type WrapRequest[Req any] struct {
	ComposeFromTyped[Req]
}

func (this *WrapRequest[Req]) BodyAny() any {

	return this.Body()
}

func (this *WrapRequest[Req]) DecoderAny() decoder.DecoderAny {

	return this.Decoder()
}

func (this *WrapRequest[Req]) HandleAny(req *http.Request) (any, error) {

	return this.Handle(req)
}
