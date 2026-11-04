package transaction

import (
	"net/http"
	"slices"

	"github.com/alumigo/function"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/errors"
)

type ComposeResponse[Data any] struct {
	response function.Factory[Data]
	encoder  encoder.Encoder[Data]

	acceptable *encoder.Acceptable[Data]

	hasBodyEncoder bool
}

func (this *ComposeResponse[Data]) SetEncoder(Encoder encoder.Encoder[Data]) {

	if Encoder == nil {
		Encoder = encoder.Encoders[Data]{}
	}

	this.encoder = Encoder
	this.acceptable = encoder.NewAcceptable[Data](Encoder)
	this.hasBodyEncoder = slices.Contains(Encoder.Components(), component.Body)
}

func (this *ComposeResponse[Data]) Encoder() encoder.Encoder[Data] {

	return this.encoder
}

func (this *ComposeResponse[Data]) SetResponse(response function.Factory[Data]) {

	this.response = response

}

func (this *ComposeResponse[Data]) Response() (body Data) {

	if this.response != nil {
		body = this.response()
	}

	return
}

//func (this *ComposeResponse[Body]) SetStatus(status uint16) {
//
//	this.status = status
//}
//
//func (this *ComposeResponse[Body]) Status() uint16 {
//
//	return this.status
//}

func (this *ComposeResponse[Res]) Handle(
	status uint16,
	response Res,
	httpRequest *http.Request,
	responseWriter http.ResponseWriter,
) error {

	if this.acceptable == nil {
		return nil
	}

	encoderResult, err := this.acceptable.Get(httpRequest)
	if err != nil {
		return err
	}

	context := httpRequest.Context()

	parameter := encoder.Parameter[Res]{
		Request:    httpRequest,
		Data:       response,
		StatusCode: status,
		Writer:     responseWriter,
		//Context:     httpRequest.Context(),
		ContentType: encoderResult.MediaType,
	}

	// ctx check
	if err = context.Err(); err != nil {
		return err
	}

	parameter.Writer.Header().Set("Content-Type", parameter.ContentType.String())

	if encoderResult.Header != nil {
		err = encoderResult.Header.Encode(parameter)
		if err != nil {
			return err
		}
	}

	// ctx check
	if err = context.Err(); err != nil {
		return err
	}
	parameter.Writer.WriteHeader(int(parameter.StatusCode))

	if encoderResult.Body != nil {

		return encoderResult.Body.Encode(parameter)

	} else if this.hasBodyEncoder {

		return errors.NewEncoderMediaTypeNotFoundFromRequest(httpRequest, this.encoder)
	}

	return nil

}
