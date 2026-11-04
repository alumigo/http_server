package response

//
//import (
//	"net/http"
//	"slices"
//
//	"github.com/alumigo/function"
//	"github.com/alumigo/http_server/component"
//	"github.com/alumigo/http_server/encoder"
//	"github.com/alumigo/http_server/response/errors"
//)
//
//type StandardConfig[Data any] struct {
//	StatusCode int
//	Body       function.Factory[Data]
//	Encoder    encoder.Encoder[Data]
//}
//
//type Standard[Data any] struct {
//	config     StandardConfig[Data]
//	acceptable *encoder.Acceptable[Data]
//
//	ComposeFromTyped[Data]
//	hasBodyEncoder bool
//}
//
//func NewStandardConfig[Data any](
//	config StandardConfig[Data],
//) Response[Data] {
//
//	result := &Standard[Data]{
//		config: config,
//	}
//
//	result.ComposeFromTyped = ComposeFromTyped[Data]{
//		ComposeResponse: result,
//	}
//
//	result.SetEncoders(config.Encoder)
//
//	return result
//}
//
//func NewStandard[Data any](
//	status int,
//	body function.Factory[Data],
//	encoders encoder.Encoder[Data],
//) Response[Data] {
//
//	return NewStandardConfig(StandardConfig[Data]{
//		StatusCode: status,
//		Body:       body,
//		Encoder:    encoders,
//	})
//}
//
//func (this *Standard[Data]) SetEncoders(Encoder encoder.Encoder[Data]) {
//
//	if Encoder == nil {
//		Encoder = encoder.Encoders[Data]{}
//	}
//
//	this.config.Encoder = Encoder
//	this.acceptable = encoder.NewAcceptable[Data](Encoder)
//	this.hasBodyEncoder = slices.Contains(Encoder.Components(), component.Body)
//}
//
//func (this *Standard[Data]) Encoder() encoder.Encoder[Data] {
//
//	return this.config.Encoder
//}
//
//func (this *Standard[Data]) Body() Data {
//
//	return this.config.Body()
//}
//
//func (this *Standard[Body]) Status() int {
//
//	return this.config.StatusCode
//}
//
//func (this *Standard[Res]) Handle(
//	httpRequest *http.Request,
//	responseWriter http.ResponseWriter,
//	responseBody Res,
//) error {
//
//	encoderResult, err := this.acceptable.Get(httpRequest)
//	if err != nil {
//		return err
//	}
//
//	parameter := encoder.Parameter[Res]{
//		Request:     httpRequest,
//		Data:        responseBody,
//		StatusCode:  this.Status(),
//		Writer:      responseWriter,
//		Context:     httpRequest.Context(),
//		ContentType: encoderResult.MediaType,
//	}
//
//	// ctx check
//	if err = parameter.Context.Err(); err != nil {
//		return err
//	}
//
//	parameter.Writer.Header().Set("Content-Type", parameter.ContentType.String())
//
//	if encoderResult.Header != nil {
//		err = encoderResult.Header.Encode(parameter)
//		if err != nil {
//			return err
//		}
//	}
//
//	// ctx check
//	if err = parameter.Context.Err(); err != nil {
//		return err
//	}
//	parameter.Writer.WriteHeader(parameter.StatusCode)
//
//	if encoderResult.Body != nil {
//
//		return encoderResult.Body.Encode(parameter)
//
//	} else if this.hasBodyEncoder {
//
//		return errors.NewEncoderMediaTypeNotFoundFromRequest(httpRequest, this.EncoderAny())
//	}
//
//	return nil
//
//}
