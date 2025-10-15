package decoder

import (
	"errors"
	"net/http"

	"github.com/aeralia/conversion/conversion"
	reflection "github.com/aeralia/reflection/value"
	accessor "github.com/aeralia/value/value"
	"github.com/gookit/goutil/arrutil"
)

type Reflection[Target any, Src accessor.Getter] struct {
	Decoder[func(Src) error]
	parsers    []conversion.Convertible
	reflection reflection.ReflectSettable
}

func NewReflection[Target any, Src accessor.Getter](
	tag string,
	decoder Decoder[func(Src) error],
	convertable []conversion.Convertible,
	opt ...reflection.ConfigFn,
) *Reflection[Target, Src] {

	convertable = arrutil.CloneSlice(convertable)

	{
		opt = append(opt, reflection.OptTypeGeneric[Target]())
		opt = append(opt, reflection.CnfStructTagList(tag))
		opt = append(opt, reflection.CnfConversion(convertable))
		reflect, err := reflection.NewContainer[reflection.ReflectSettable](reflection.ConfigFns(opt).ToOption())

		if err != nil {
			panic(err)
		}
		value := reflect.Get()
		if containers, ok := value.(conversion.Containers); ok {

			opt = append([]reflection.ConfigFn{reflection.CnfConversion(containers.Convertibles())}, opt...)
		}
	}

	reflect, err := reflection.NewContainer[reflection.ReflectSettable](
		reflection.ConfigFns(opt).ToOption(),
	)
	if err != nil {
		panic(err)
	}

	result := &Reflection[Target, Src]{
		Decoder:    decoder,
		reflection: reflect,
	}

	return result
}

func (this *Reflection[Target, Src]) Initialize(target Target) error {

	return this.Decoder.Initialize(func(s Src) error {
		return nil
	})
}

func (this *Reflection[Target, Src]) Unwrap() any {
	return this.Decoder
}

func (this *Reflection[Target, Src]) Reflection() reflection.ReflectValue {

	return this.reflection
}

func (this *Reflection[Target, Src]) Decode(req *http.Request, target Target) (Target, error) {

	var err error

	reflection := this.reflection.Clone().(reflection.ReflectSettable)
	err = reflection.Set(target)
	if err != nil {
		return target, err
	}
	_, err = this.Decoder.Decode(req, func(s Src) error {

		return reflection.Set(s)
	})
	if err != nil {
		return target, err
	}

	asserted, ok := reflection.Get().(Target)
	if !ok {
		return target, errors.New("TODO assigned value is not Target")
	}
	return asserted, nil
}
