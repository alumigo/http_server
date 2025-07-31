package handler_error

import (
	"context"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_server/http_server_body"
	"github.com/aeralia/i18n/i18n"
	"github.com/aeralia/i18n/language"
	"github.com/aeralia/validator/validator_error"
	"github.com/aeralia/validator/validator_result"
	"github.com/aeralia/wrapper/wrapper"
)

type Validator struct {
	languages *language.Map[i18n.I18n[validator_error.Code]]
}

func NewValidator(
	languages *language.Map[i18n.I18n[validator_error.Code]],
) *Validator {

	return &Validator{
		languages: languages,
	}
}

func (receiver *Validator) Status() int {

	return 422
}

func (receiver *Validator) Handle(
	ctx context.Context,
	in error,
	out map[string]any,
) (map[string]any, error) {

	validatorError, ok := errors.As[validator_error.Error](in)
	if !ok {
		return out, in
	}
	errorLanguage, ok := wrapper.Unwraps[http_server_body.ErrorLanguage](in)
	if ok {
		lang := errorLanguage.Language()
		in = errorLanguage.Unwrap()
		handler := receiver.languages.Get(lang)
		return receiver.HandleMessage(handler, out, validatorError), nil

	}
	handler := receiver.languages.Default()
	return receiver.HandleMessage(handler, out, validatorError), nil

}

func (receiver *Validator) HandleMessage(handler i18n.I18n[validator_error.Code], out map[string]any, in validator_error.Error) map[string]any {

	messages := validator_result.Results(in.Translate(handler)).ToMap(".")
	for key, value := range messages {
		out[key] = value
	}

	return out
}

//
//import (
//	"context"
//	"fmt"
//	"github.com/elnormous/contenttype"
//	errors2 "gogon/errors/handler"
//	"gogon/http_server/body"
//	"gogon/http_server/encoder"
//	"gogon/http_server/response/data"
//	"gogon/validator_errorors"
//	"gogon/validator/handler"
//)
//
//type ValidatorErrorType = data.Error[[]*handler.Result]
//
//type Validation struct {
//	*body.StdContainer[*ValidatorErrorType]
//	Get errors2.Get[error, []*handler.Result]
//
//	//errors2.Handlers[*errors.Validator, []*handler.Result]
//}
//
//func NewValidation(
//	Get errors2.Get[error, []*handler.Result],
//) *Validation {
//	return &Validation{
//		StdContainer: body.NewStdContainer[*ValidatorErrorType](body.NewStruct[*ValidatorErrorType]()),
//		Get:      Get,
//	}
//}
//
//func (g *Validation) GetStatus() int {
//	return 422
//}
//
//func (g *Validation) IsHandleable(value error) (error, bool) {
//
//	return errors.AssertValidator(value)
//	//return val, val != nil
//}
//
//func (g *Validation) Handle(ctx context.Context, req error) (*ValidatorErrorType, error) {
//
//	//val := errors.IsType(req)
//	//if val == nil {
//	//	return nil, nil
//	//}
//
//	//Errors, _ := val.RecursiveFlat()
//
//	//message := errors2.NewAssertedError[*errors.Validator, []*handler.Result](g.Get)
//	info := g.Get.Handle(req)
//
//	return &ValidatorErrorType{
//		Code:    "INPUT:INVALID",
//		Message: "Invalid Input",
//		Info:    info,
//	}, nil
//}
//
//func (g *Validation) GetErrors() []error {
//	return nil
//}
//
//func (g *Validation) GetEncoder() encoder.Encoders[*ValidatorErrorType] {
//
//	return encoder.Encoders[*ValidatorErrorType]{
//		encoder.NewJsonWithParameter[*ValidatorErrorType](contenttype.Parameters{
//			"charset": "utf-8",
//		}),
//		encoder.NewStringPlainTextFn[*ValidatorErrorType, string](func(d *ValidatorErrorType) (string, error) {
//			return fmt.Sprintf("%s %s", d.Message, d.Code), nil
//		}),
//	}
//}
