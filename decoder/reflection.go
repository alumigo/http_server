package decoder

import (
	"errors"
	"github.com/aeralia/conversion/conversion"
	reflection "github.com/aeralia/reflection/reflection_value"
	accessor "github.com/aeralia/value/value"
	"github.com/gookit/goutil/arrutil"
	"net/http"
)

//type Reflection2Extraction[Decoders any] func(*http.Request, Decoder[Decoders]) (accessor.ValueI, error)

type Reflection[Target any, Src accessor.Get] struct {
	Decoder[func(Src) error]
	parsers    []conversion.Convertible
	reflection reflection.ReflectSettable
}

func NewReflection[Target any, Src accessor.Get](
	tag string,
	decoder Decoder[func(Src) error],
	convertable []conversion.Convertible,
	opt ...reflection.Opt,
) *Reflection[Target, Src] {

	//target := reflection.AutoType[Target](tag, nil, "", false).New().Interface()

	convertable = arrutil.CloneSlice(convertable)

	{
		opt = append(opt, reflection.OptTypeGeneric[Target]())
		opt = append(opt, reflection.OptStructTagIterator(tag))
		opt = append(opt, reflection.OptConversion(convertable))
		reflect, err := reflection.Auto[reflection.ReflectSettable](reflection.Opts(opt).ToOption())

		if err != nil {
			panic(err)
		}
		value := reflect.Get()
		if containers, ok := value.(conversion.Containers); ok {

			opt = append([]reflection.Opt{reflection.OptConversion(containers.Convertibles())}, opt...)
			//option.OptConversionReceiver
			//convertable = append(containers.Convertibles(), convertable...)
		}
	}

	reflect, err := reflection.Auto[reflection.ReflectSettable](
		//reflection.OptReflectionType[Target](),
		//reflection.OptConversion(convertable),
		//reflection.OptTag(tag),
		reflection.Opts(opt).ToOption(),
	)
	if err != nil {
		panic(err)
	}

	result := &Reflection[Target, Src]{
		Decoder:    decoder,
		reflection: reflect,
		//reflection: reflection.AutoType[Target](tag, convertable, "", false),
	}

	return result
}

func (this *Reflection[Target, Src]) Initialize(target Target) {

	//var tmp Src
	//container := accessor.NewValue[Src](tmp)
	this.Decoder.Initialize(func(s Src) error {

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

	//io := io.NewStdInOut[accessor.Get](nil)
	//var tmp Src
	//container := accessor.NewValue[Src](tmp)
	//
	//_, err := this.Decoder.Decode(req, container)
	//if err != nil {
	//	return target, err
	//}
	var err error

	reflection := this.reflection.Clone().(reflection.ReflectSettable)
	err = reflection.Set(target)
	if err != nil {
		return target, err
	}
	_, err = this.Decoder.Decode(req, func(s Src) error {

		return reflection.MergeValue(s)
	})
	if err != nil {
		return target, err
	}
	//reflection.

	//assigned, err := this.reflection.AssignValue(target, io.Get)
	//if err != nil {
	//	return target, err
	//}

	asserted, ok := reflection.Get().(Target)
	if !ok {
		return target, errors.New("TODO assigned value is not Target")
	}
	return asserted, nil
}
