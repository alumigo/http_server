package encoder

import (
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_server/body"
	"github.com/aeralia/http_server/io"
	"github.com/aeralia/reflection/value"
	"net/http"
)

type Reflection[Target any] struct {
	Encoder[io.Output[any]]
	body   value.ReflectSettable
	header value.ReflectSettable
}

func NewReflection[Target any](
	parser []conversion.Convertible,
	decoder Encoder[io.Output[any]],
	bodyTag string,
	headerTag string,
	omissionTag string,
) *Reflection[Target] {

	result := &Reflection[Target]{
		Encoder: decoder,
		//body:    reflection.AutoType[Target](bodyTag, parser, omissionTag, false),
		//header:  reflection.AutoType[Target](headerTag, parser, omissionTag, false),
	}

	var err error
	result.body, err = value.NewContainer[value.ReflectSettable](value.ConfigFns{
		value.OptTypeGeneric[Target](),
		value.CnfStructTagList(bodyTag),
		value.CnfConversion(parser),
		value.CnfStructTagOmission(omissionTag),
	}.ToOption())
	if err != nil {
		panic(err)
	}
	result.header, err = value.NewContainer[value.ReflectSettable](value.ConfigFns{
		value.OptTypeGeneric[Target](),
		value.CnfStructTagList(headerTag),
		value.CnfConversion(parser),
		value.CnfStructTagOmission(omissionTag),
	}.ToOption())
	if err != nil {
		panic(err)
	}

	return result
}

func (this *Reflection[Target]) Body() value.ReflectValue {
	return this.body
}

func (this *Reflection[Target]) Header() value.ReflectValue {
	return this.header
}

func (this *Reflection[Target]) Encode(parameter Parameter[Target]) error {

	bdy := this.body.Clone().(value.ReflectSettable)
	err := bdy.Set(parameter.Data)
	if err != nil {
		return err
	}
	b, err := bdy.Extract()
	if err != nil {
		return err
	}

	header := this.header.Clone().(value.ReflectSettable)
	err = header.Set(parameter.Data)
	if err != nil {
		return err
	}
	h, err := header.Extract()
	if err != nil {
		return err
	}

	resHeader := http.Header{}

	// TODO FIX HEADER setter
	headerMap, hok := h.(map[string]any)
	if hok {
		errr := HeaderFromMap(resHeader, headerMap)
		if errr != nil {
			return errr
		}
	}
	binder := body.NewHeaderInOut[any](b, resHeader)
	// TODO FIX ENCODER
	err = this.Encoder.Encode(ParameterWithData[Target, io.Output[any]](parameter, binder))
	if err != nil {
		return err
	}

	return nil
}

func (this *Reflection[Target]) Encode2(parameter Parameter[Target]) error {

	bdy := this.body.Clone().(value.ReflectSettable)
	err := bdy.Set(parameter.Data)
	if err != nil {
		return err
	}
	b, err := bdy.Extract()
	if err != nil {
		return err
	}

	header := this.header.Clone().(value.ReflectSettable)
	err = header.Set(parameter.Data)
	if err != nil {
		return err
	}
	_, err = header.Extract()
	if err != nil {
		return err
	}

	binder := body.NewHeaderInOut[any](b, nil)

	err = this.Encoder.Encode(ParameterWithData[Target, io.Output[any]](parameter, binder))
	if err != nil {
		return err
	}

	return nil
}
