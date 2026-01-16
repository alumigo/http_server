package handler_error

import (
	"context"
	template2 "text/template"

	"github.com/aeralia/errors/handler"
	"github.com/aeralia/errors/handlers"
	"github.com/aeralia/i18n/language_mapped"
	"github.com/aeralia/i18n/translatable"
	handler2 "github.com/aeralia/validator/errors/handler"
	"github.com/aeralia/validator/translation"
	"github.com/aeralia/value/container"
	"golang.org/x/text/language"

	"github.com/aeralia/i18n/i18n"
	"github.com/aeralia/i18n/language"
)

type Validator struct {
	languages *i18n_language.Map[i18n.I18n[string]]
}

func NewValidator(
	languages *i18n_language.Map[i18n.I18n[string]],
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

	tmpl := template2.New("")

	templatez := translatable.NewTemplate(tmpl)
	Types := translatable.NewTypeEn().TranslateValue

	var err error
	_, err = translation.NewEn(
		tmpl,
		Types,
		translatable.NewValueEn(Types).TranslateValue,
		templatez.Translate,
	)
	if err != nil {
		panic(err)
	}

	tMap := language_mapped.NewLanguageMapped[translatable.Translatable](map[language.Tag]translatable.Translatable{
		language.English: templatez,
	}, templatez)

	h := handlers.Handlers{
		handler.NewToAny(handler2.NewValidator(tMap)),
		handler.NewToAny(handler2.NewValidatorMap(tMap)),
		handler.NewToAny(handler2.NewValidators(tMap)),
	}

	result, err := h.Handle(in, language.English, nil)

	if serializable, ok := result.(container.Serializable); ok {
		out["error"], _ = serializable.Serialized()
	} else {
		out["error"] = result
	}

	return out, err

	//validatorError, ok := errors.As[validator_error.Error](in)
	//if !ok {
	//	return out, in
	//}
	//errorLanguage, ok := wrapper.Unwraps[body.ErrorLanguage](in)
	//if ok {
	//	lang := errorLanguage.Language()
	//	in = errorLanguage.Unwrap()
	//	handler := receiver.languages.Get(lang)
	//	return receiver.HandleMessage(handler, out, validatorError), nil
	//
	//}
	//handler := receiver.languages.Default()
	//return receiver.HandleMessage(handler, out, validatorError), nil

}

//
//func (receiver *Validator) HandleMessage2(handler i18n.I18n[validator_error.Code], out map[string]any, in validator_error.Error) map[string]any {
//
//	messages := key_message.Results(in.Translate(handler)).ToMap(".")
//	for key, value := range messages {
//		out[key] = value
//	}
//
//	return out
//}
//
//func (receiver *Validator) Handle2(
//	ctx context.Context,
//	in error,
//	out map[string]any,
//) (map[string]any, error) {
//
//	validatorError, ok := errors.As[validator_error.Error](in)
//	if !ok {
//		return out, in
//	}
//	errorLanguage, ok := wrapper.Unwraps[body.ErrorLanguage](in)
//	if ok {
//		lang := errorLanguage.Language()
//		in = errorLanguage.Unwrap()
//		handler := receiver.languages.Get(lang)
//		return receiver.HandleMessage(handler, out, validatorError), nil
//
//	}
//	handler := receiver.languages.Default()
//	return receiver.HandleMessage(handler, out, validatorError), nil
//
//}
//
//func (receiver *Validator) HandleMessage2(handler i18n.I18n[validator_error.Code], out map[string]any, in validator_error.Error) map[string]any {
//
//	messages := key_message.Results(in.Translate(handler)).ToMap(".")
//	for key, value := range messages {
//		out[key] = value
//	}
//
//	return out
//}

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
//type ValidatorErrorType = data.Error[[]*handler.Single]
//
//type Validation struct {
//	*body.StdContainer[*ValidatorErrorType]
//	Get errors2.Get[error, []*handler.Single]
//
//	//errors2.Handlers[*errors.Validator, []*handler.Single]
//}
//
//func NewValidation(
//	Get errors2.Get[error, []*handler.Single],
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
//func (g *Validation) HandleT(ctx context.Context, req error) (*ValidatorErrorType, error) {
//
//	//val := errors.IsType(req)
//	//if val == nil {
//	//	return nil, nil
//	//}
//
//	//Messages, _ := val.RecursiveFlat()
//
//	//message := errors2.NewAssertedError[*errors.Validator, []*handler.Single](g.Get)
//	info := g.Get.HandleT(req)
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
//func (g *Validation) GetEncoder() encoder.EncodersT[*ValidatorErrorType] {
//
//	return encoder.EncodersT[*ValidatorErrorType]{
//		encoder.NewJsonWithParameter[*ValidatorErrorType](contenttype.Parameters{
//			"charset": "utf-8",
//		}),
//		encoder.NewStringPlainTextFn[*ValidatorErrorType, string](func(d *ValidatorErrorType) (string, error) {
//			return fmt.Sprintf("%s %s", d.Message, d.Code), nil
//		}),
//	}
//}
