package decoder

import (
	"errors"
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_server/io"
	reflection "github.com/aeralia/reflection/reflection_value"
	accessor "github.com/aeralia/value/value"
	"github.com/gookit/goutil/arrutil"
	"net/http"
)

//type Reflection2Extraction[Decoders any] func(*http.Request, Decoder[Decoders]) (accessor.ValueI, error)

type Reflection[Target any] struct {
	Decoder[io.Input[accessor.Value]]
	parsers    []conversion.Convertible
	reflection reflection.ReflectSettable
}

func NewReflection[Target any](
	tag string,
	decoder Decoder[io.Input[accessor.Value]],
	convertable []conversion.Convertible,
	opt ...reflection.Opt,
) *Reflection[Target] {

	//target := reflection.AutoType[Target](tag, nil, "", false).New().Interface()

	convertable = arrutil.CloneSlice(convertable)

	{
		opt = append(opt, reflection.OptTypeGeneric[Target]())
		opt = append(opt, reflection.OptStructTagIterator(tag))
		opt = append(opt, reflection.OptConversion(convertable))
		reflect, err := reflection.Auto[reflection.ReflectSettable](opt, nil)

		if err != nil {
			panic(err)
		}
		value := reflect.Value()
		if containers, ok := value.(conversion.Containers); ok {

			opt = append([]reflection.Opt{reflection.OptConversion(containers.Convertibles())}, opt...)
			//option.OptionConversion
			//convertable = append(containers.Convertibles(), convertable...)
		}
	}

	reflect, err := reflection.Auto[reflection.ReflectSettable](
		//reflection.OptReflectionType[Target](),
		//reflection.OptConversion(convertable),
		//reflection.OptTag(tag),
		opt, nil,
	)
	if err != nil {
		panic(err)
	}

	result := &Reflection[Target]{
		Decoder:    decoder,
		reflection: reflect,
		//reflection: reflection.AutoType[Target](tag, convertable, "", false),
	}

	return result
}

func (s *Reflection[Target]) Unwrap() any {
	return s.Decoder
}

func (s *Reflection[Target]) Reflection() reflection.ReflectValue {

	return s.reflection
}

func (s *Reflection[Target]) Decode(req *http.Request, target Target) (Target, error) {

	io := io.NewStdInOut[accessor.Value](nil)

	_, err := s.Decoder.Decode(req, io)
	if err != nil {
		return target, err
	}

	reflection := s.reflection.Clone().(reflection.ReflectSettable)
	err = reflection.Set(target)
	if err != nil {
		return target, err
	}
	err = reflection.MergeValue(io.Value)
	if err != nil {
		return target, err
	}
	//reflection.

	//assigned, err := s.reflection.AssignValue(target, io.Value)
	//if err != nil {
	//	return target, err
	//}

	asserted, ok := reflection.Value().(Target)
	if !ok {
		return target, errors.New("TODO assigned value is not Target")
	}
	return asserted, nil
}
