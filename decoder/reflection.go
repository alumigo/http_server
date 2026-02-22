package decoder

import (
	"errors"
	"net/http"

	"github.com/aeralia/conversion/conversion"
	reflection "github.com/aeralia/reflection/container"
	reflection2 "github.com/aeralia/reflection/reflection"
	accessor "github.com/aeralia/value/container"
	"github.com/gookit/goutil/arrutil"
)

type Reflection[Target any, Src accessor.Get] struct {
	DecoderT[func(Src) error]
	parsers    []conversion.Conversion
	reflection reflection.Assign
}

func NewReflection[Target any, Src accessor.Get](
	tag string,
	decoder DecoderT[func(Src) error],
	convertable []conversion.Conversion,
	opt ...reflection.ConfigFn,
) *Reflection[Target, Src] {

	convertable = arrutil.CloneSlice(convertable)

	{
		//opt = append(opt, reflection.OptTypeGeneric[Target]())
		opt = append(opt, reflection.CnfStructTagList(tag))
		opt = append(opt, reflection.CnfConversion(convertable))
		reflect, ok, err := reflection.NewAssign(
			reflection.NewOption(reflection.OptTypeGeneric[Target]()).ReflectType(),
			reflection.NewConfig(opt...),
			//reflection.ConfigFns(opt).ToOption(),
		)

		if err != nil {
			panic(err)
		}
		if !ok {
			panic(ok)
		}
		value := reflect.NewAddressableValue().Interface()
		if containers, ok := value.(conversion.Containers); ok {

			opt = append([]reflection.ConfigFn{reflection.CnfConversion(containers.Convertibles())}, opt...)
		}
	}

	reflect, ok, err := reflection.NewAssign(
		reflection.NewOption(reflection.OptTypeGeneric[Target]()).ReflectType(),
		reflection.NewConfig(opt...),
	)
	if !ok {
		panic(ok)
	}
	if err != nil {
		panic(err)
	}

	result := &Reflection[Target, Src]{
		DecoderT:   decoder,
		reflection: reflect,
	}

	return result
}

func (this *Reflection[Target, Src]) Initialize(target Target) error {

	//return this.DecoderT.Initialize(func(s Src) error {
	//	return nil
	//})
	//
	return nil
}

func (this *Reflection[Target, Src]) Unwrap() any {
	return this.DecoderT
}

func (this *Reflection[Target, Src]) Schema() reflection.Assign {

	return this.reflection
}

func (this *Reflection[Target, Src]) DecodeT( /*rrr Request,*/ req *http.Request, target Target) (Target, error) {

	var err error

	rValue := reflection2.AddressableOf(target)

	//reflection := this.reflection.Clone().(reflection.ReflectSettable)
	//err = reflection.Set(target)
	//if err != nil {
	//	return target, err
	//}
	_, err = this.DecoderT.DecodeT( /*rrr,*/ req, func(s Src) error {

		return this.reflection.Set(rValue, s)
	})
	if err != nil {
		return target, err
	}

	asserted, ok := rValue.Interface().(Target)
	if !ok {
		return target, errors.New("TODO assigned value is not Target")
	}
	return asserted, nil
}
