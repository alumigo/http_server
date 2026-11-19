package transaction

import (
	"github.com/alumigo/function"
)

type ComposeRequest[R any] struct {
	request function.Factory[R]

	//decoderComponent *decoder.Cached[R]
	//decoderBody      *decoder.Cached[R]
	//decoders         []decoder.Decoder[R]
}

//
//func (this *ComposeRequest[Data]) SetDecoder(decoders ...decoder.Decoder[Data]) {
//
//	{
//		Decoders := lo.Filter(decoders, func(value decoder.Decoder[Data], _ int) bool {
//			return value.Component() == component.Body
//		})
//		if len(Decoders) > 0 {
//			this.decoderBody = decoder.NewCached(Decoders)
//		}
//	}
//
//	{
//		Decoders := lo.Filter(decoders, func(value decoder.Decoder[Data], _ int) bool {
//			return value.Component() != component.Body
//		})
//		if len(Decoders) > 0 {
//			this.decoderComponent = decoder.NewCached(Decoders)
//		}
//	}
//
//	this.decoders = decoders
//
//}
//
//func (this *ComposeRequest[Data]) Decoder() []decoder.Decoder[Data] {
//
//	return this.decoders
//}

func (this *ComposeRequest[Data]) SetRequest(body function.Factory[Data]) {

	this.request = body
}

func (this *ComposeRequest[Data]) Request() (body Data) {

	if this.request != nil {

		body = this.request()
	}

	return
}

//
//func (this *ComposeRequest[Req]) HandleRequest(req *http.Request) (result Req, err error) {
//
//	result = this.Request()
//	var decoders []decoder.Decoder[Req]
//
//	if this.decoderBody != nil {
//
//		decoders, err = this.decoderBody.FilterRequest(req)
//		if err != nil {
//			return
//		}
//
//		if len(decoders) == 0 {
//			return result, errors.NewUnsupportedContentType(req)
//		}
//
//		result, err = decoder.Decodes[Req](decoders, req, result)
//
//		if err != nil {
//			return
//		}
//	}
//
//	if this.decoderComponent != nil {
//
//		decoders, err = this.decoderComponent.FilterRequest(req)
//		if err != nil {
//			return
//		}
//
//		result, err = decoder.Decodes[Req](decoders, req, result)
//
//		if err != nil {
//			return
//		}
//	}
//
//	return
//
//}
