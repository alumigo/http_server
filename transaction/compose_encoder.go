package transaction

import (
	"net/http"

	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/errors"
	"github.com/alumigo/http_server/transaction/handler"
	"github.com/samber/lo"
)

type ComposeEncoderHandleParam[Res any] struct {
	encoder.Parameter[Res]
	Encoder ComposeEncoderHandleParamEncoder[Res]
}

type ComposeEncoderHandleParamEncoder[Res any] struct {
	Body    encoder.Encoder[Res]
	Headers []encoder.Encoder[Res]
}

//	type ComposeEncoderHandleRequestReturn[Res any] struct {
//		Headers     []encoder.Encoder[Res]
//		Body        encoder.Encoder[Res]
//		ContentType contenttype.MediaType
//	}
type ComposeEncoder[Data any] struct {
	encoder []encoder.Encoder[Data]

	bodyEncoder   *encoder.Acceptable[Data]
	headerEncoder *encoder.Acceptable[Data]
}

func (this *ComposeEncoder[Data]) SetEncoder(encoders ...encoder.Encoder[Data]) {

	this.encoder = encoders

	{
		filtered := lo.Filter(encoders, func(value encoder.Encoder[Data], _ int) bool {
			return value.Component() == component.Body
		})
		if len(filtered) > 0 {
			this.bodyEncoder = encoder.NewAcceptable[Data](filtered...)
		}

	}
	{
		filtered := lo.Filter(encoders, func(value encoder.Encoder[Data], _ int) bool {
			return value.Component() == component.Header
		})
		if len(filtered) > 0 {
			this.headerEncoder = encoder.NewAcceptable[Data](filtered...)
		}

	}

}

func (this *ComposeEncoder[Data]) Encoder() []encoder.Encoder[Data] {

	return this.encoder
}

func (this *ComposeEncoder[Res]) GetEncoderForRequest(
	httpRequest *http.Request,
) (
	result handler.ParameterEncoder[Res],
	err error,
) {

	if this.bodyEncoder != nil {
		var bodyEncoderResult encoder.EncodersAcceptableMediaTypeResult[Res]
		bodyEncoderResult, err = this.bodyEncoder.Get(httpRequest)
		if err != nil {
			return
		}
		if len(bodyEncoderResult.Encoders) == 0 {
			err = errors.NewUnsupportedAccept(httpRequest)
			return
		}

		result.Body = bodyEncoderResult.Encoders[0]
		result.ContentType = bodyEncoderResult.MediaType
	}

	if this.headerEncoder != nil {
		var headerEncoderResult encoder.EncodersAcceptableMediaTypeResult[Res]
		headerEncoderResult, err = this.headerEncoder.Get(httpRequest)
		if err != nil {
			return
		}
		result.Headers = headerEncoderResult.Encoders
	}

	return
}

func (this *ComposeEncoder[Res]) Encode(
	param ComposeEncoderHandleParam[Res],
) (err error) {

	context := param.HttpRequest.Context()

	// ctx check
	if err = context.Err(); err != nil {
		return err
	}

	for _, Encoder := range param.Encoder.Headers {

		err = Encoder.Encode(param.Parameter)
		if err != nil {
			return err
		}
	}

	if param.Encoder.Body != nil {
		return param.Encoder.Body.Encode(param.Parameter)
	}

	return

}
