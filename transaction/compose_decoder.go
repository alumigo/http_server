package transaction

import (
	"net/http"

	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/errors"
	"github.com/samber/lo"
)

type ComposeDecoder[R any] struct {
	decoderComponent *decoder.Cached[R]
	decoderBody      *decoder.Cached[R]
	decoders         []decoder.Decoder[R]
}

func (this *ComposeDecoder[Data]) SetDecoder(decoders ...decoder.Decoder[Data]) {

	{
		Decoders := lo.Filter(decoders, func(value decoder.Decoder[Data], _ int) bool {
			return value.Component() == component.Body
		})
		if len(Decoders) > 0 {
			this.decoderBody = decoder.NewCached(Decoders)
		}
	}

	{
		Decoders := lo.Filter(decoders, func(value decoder.Decoder[Data], _ int) bool {
			return value.Component() != component.Body
		})
		if len(Decoders) > 0 {
			this.decoderComponent = decoder.NewCached(Decoders)
		}
	}

	this.decoders = decoders

}

func (this *ComposeDecoder[Data]) Decoder() []decoder.Decoder[Data] {

	return this.decoders
}

func (this *ComposeDecoder[Req]) Decode(result Req, req *http.Request) (Req, error) {

	var decoders []decoder.Decoder[Req]
	var err error

	if this.decoderBody != nil {

		decoders, err = this.decoderBody.FilterRequest(req)
		if err != nil {
			return result, err
		}

		if len(decoders) == 0 {
			return result, errors.NewUnsupportedContentType(req)
		}

		result, err = decoder.Decodes[Req](decoders, req, result)

		if err != nil {
			return result, err

		}
	}

	if this.decoderComponent != nil {

		decoders, err = this.decoderComponent.FilterRequest(req)
		if err != nil {
			return result, err

		}

		result, err = decoder.Decodes[Req](decoders, req, result)

		if err != nil {
			return result, err

		}
	}

	return result, err

}
