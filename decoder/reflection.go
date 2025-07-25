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

type Reflection[Target any] struct {
	Decoder[accessor.TSet[accessor.Get]]
	parsers    []conversion.Convertible
	reflection reflection.ReflectSettable
}

func NewReflection[Target any](
	tag string,
	decoder Decoder[accessor.TSet[accessor.Get]],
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
		value := reflect.Get()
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

	//io := io.NewStdInOut[accessor.Get](nil)

	container := accessor.NewValue[accessor.Get](nil)

	_, err := s.Decoder.Decode(req, container)
	if err != nil {
		return target, err
	}

	reflection := s.reflection.Clone().(reflection.ReflectSettable)
	err = reflection.Set(target)
	if err != nil {
		return target, err
	}
	err = reflection.MergeValue(container.Get())
	if err != nil {
		return target, err
	}
	//reflection.

	//assigned, err := s.reflection.AssignValue(target, io.Get)
	//if err != nil {
	//	return target, err
	//}

	asserted, ok := reflection.Get().(Target)
	if !ok {
		return target, errors.New("TODO assigned value is not Target")
	}
	return asserted, nil
}
