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

	//hasBodyEncoder bool
}

func (this *ComposeEncoder[Data]) SetEncoder(encoders ...encoder.Encoder[Data]) {

	this.encoder = encoders
	//if Encoder == nil {
	//	Encoder = encoder.Encoders[Data]{}
	//}
	{
		filtered := lo.Filter(encoders, func(value encoder.Encoder[Data], _ int) bool {
			return value.Component() == component.Body
		})
		this.bodyEncoder = encoder.NewAcceptable[Data](filtered)

	}
	{
		filtered := lo.Filter(encoders, func(value encoder.Encoder[Data], _ int) bool {
			return value.Component() == component.Header
		})
		this.headerEncoder = encoder.NewAcceptable[Data](filtered)

	}
	//this.encoder = Encoder
	//this.acceptable = encoder.NewAcceptable[Data](Encoder)
	//this.hasBodyEncoder = slices.Contains(Encoder.Components(), component.Body)
}

func (this *ComposeEncoder[Data]) Encoder() []encoder.Encoder[Data] {

	return this.encoder
}

//func (this *ComposeEncoder[Body]) SetStatus(status uint16) {
//
//	this.status = status
//}
//
//func (this *ComposeEncoder[Body]) Status() uint16 {
//
//	return this.status
//}

func (this *ComposeEncoder[Res]) GetEncoderForRequest(
	httpRequest *http.Request,
) (
	//headers []encoder.Encoder[Res],
	//body encoder.Encoder[Res],
	//mediatype contenttype.MediaType,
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
	// status uint16,
	// response Res,
	// encoderHeaders []encoder.Encoder[Res],
	// encoderBody encoder.Encoder[Res],
	// mediaType contenttype.MediaType,
	// httpRequest *http.Request,
	// responseWriter http.ResponseWriter,
) (err error) {

	//var headers []encoder.Encoder[Res]
	//var body encoder.Encoder[Res]
	//var mediatype contenttype.MediaType
	//
	//if this.bodyEncoder != nil {
	//	bodyEncoderResult, err := this.bodyEncoder.Get(httpRequest)
	//	if err != nil {
	//		return err
	//	}
	//	if len(bodyEncoderResult.Encoders) == 0 {
	//		return errors.NewUnsupportedAccept(httpRequest)
	//	}
	//	body = bodyEncoderResult.Encoders[0]
	//	mediatype = bodyEncoderResult.MediaType
	//}
	//
	//if this.headerEncoder != nil {
	//	headerEncoderResult, err := this.headerEncoder.Get(httpRequest)
	//	if err != nil {
	//		return err
	//	}
	//	headers = headerEncoderResult.Encoders
	//}
	//
	context := param.Request.Context()

	//parameter := encoder.Parameter[Res]{
	//	Request:    httpRequest,
	//	Data:       response,
	//	StatusCode: status,
	//	Writer:     responseWriter,
	//	//Context:     httpRequest.Context(),
	//	//ContentType: bodyEncoderResult.MediaType,
	//	ContentType: mediaType,
	//}

	// ctx check
	if err = context.Err(); err != nil {
		return err
	}

	param.Writer.Header().Set("Content-Type", param.ContentType.String())

	for _, Encoder := range param.EncoderHeaders {

		err = Encoder.Encode(param.Parameter)
		if err != nil {
			return err
		}
	}

	// ctx check
	if err = context.Err(); err != nil {
		return err
	}
	param.Writer.WriteHeader(param.StatusCode)

	//encoderBody.Encode(parameter)
	//
	//if bodyEncoderResult.Body != nil {
	//
	//	return bodyEncoderResult.Body.Encode(parameter)
	//
	//} else if this.hasBodyEncoder {
	//
	//	return errors.NewEncoderMediaTypeNotFoundFromRequest(httpRequest, this.encoder)
	//}

	return param.EncoderBody.Encode(param.Parameter)

}
