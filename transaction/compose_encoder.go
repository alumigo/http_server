package transaction

import (
	"net/http"

	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/errors"
	"github.com/elnormous/contenttype"
	"github.com/samber/lo"
)

type ComposeEncoderHandleParam[Res any] struct {
	encoder.Parameter[Res]
	EncoderHeaders []encoder.Encoder[Res]
	EncoderBody    encoder.Encoder[Res]
}

type ComposeEncoderHandleRequestReturn[Res any] struct {
	EncoderHeaders []encoder.Encoder[Res]
	EncoderBody    encoder.Encoder[Res]
	ContentType    contenttype.MediaType
}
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

	result ComposeEncoderHandleRequestReturn[Res],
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

		result.EncoderBody = bodyEncoderResult.Encoders[0]
		result.ContentType = bodyEncoderResult.MediaType
	}

	if this.headerEncoder != nil {
		var headerEncoderResult encoder.EncodersAcceptableMediaTypeResult[Res]
		headerEncoderResult, err = this.headerEncoder.Get(httpRequest)
		if err != nil {
			return
		}
		result.EncoderHeaders = headerEncoderResult.Encoders
	}

	return
}

func (this *ComposeEncoder[Res]) Encode(
	param ComposeEncoderHandleParam[Res],
) (err error) {

	context := param.Request.Context()

	// ctx check
	if err = context.Err(); err != nil {
		return err
	}

	//param.Writer.Header().Set("Content-Type", param.ContentType.String())

	for _, Encoder := range param.EncoderHeaders {

		err = Encoder.Encode(param.Parameter)
		if err != nil {
			return err
		}
	}

	//// ctx check
	//if err = context.Err(); err != nil {
	//	return err
	//}
	//param.Writer.WriteHeader(param.StatusCode)

	if param.EncoderBody != nil {
		return param.EncoderBody.Encode(param.Parameter)
	}

	return

}
