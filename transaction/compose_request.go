package transaction

import (
	"net/http"
	"slices"

	"github.com/alumigo/function"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/decoder"
)

type ComposeRequest[R any] struct {
	request        function.Factory[R]
	decoders       *decoder.Cached[R]
	hasBodyDecoder bool
}

func (this *ComposeRequest[Data]) SetDecoder(Decoders decoder.Decoder[Data]) {

	this.decoders = decoder.NewCached(Decoders)
	this.hasBodyDecoder = slices.Contains(Decoders.Components(), component.Body)

}

func (this *ComposeRequest[Data]) Decoder() decoder.Decoder[Data] {

	return this.decoders.Decoder()
}

func (this *ComposeRequest[Data]) SetRequest(body function.Factory[Data]) {

	this.request = body
}

func (this *ComposeRequest[Data]) Request() (body Data) {

	if this.request != nil {

		body = this.request()
	}

	return
}

func (this *ComposeRequest[Req]) Handle(req *http.Request) (result Req, err error) {

	result = this.Request()

	if this.decoders != nil {
		result, err = this.decoders.Decode(req, result)
	}

	return

}
