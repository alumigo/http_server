package data

import (
	"strconv"

	"github.com/alumigo/container"
	errors2 "github.com/alumigo/errors"
)

type HttpFormSlice struct {
	values []container.GetAny
}

func NewHttpFormSlice(values []HttpFormPair) (result *HttpFormSlice, ok bool) {

	if len(values) == 0 {
		return nil, false
	}

	result, ok = NewHttpFormSliceSequence(values)
	if ok {
		return
	}

	return NewHttpFormSliceBlankKey(values)
}

func NewHttpFormSliceSequence(values []HttpFormPair) (*HttpFormSlice, bool) {

	mapped := map[string][]HttpFormPair{}

	for _, value := range values {

		if len(value.Key) == 0 {

			return nil, false
		}

		if value.Key[0] == "" {

			return nil, false
		}

		mapped[value.Key[0]] = append(mapped[value.Key[0]], HttpFormPair{
			Key:   value.Key[1:],
			Value: value.Value,
		})
	}

	result := &HttpFormSlice{}

	i := 0
	for {

		key := strconv.Itoa(i)
		res, ok := mapped[key]
		if !ok {
			break
		}

		delete(mapped, key)
		parsed := NewHttpFormAuto(res)
		result.values = append(result.values, parsed)
		i++
	}

	if len(mapped) > 0 {

		return nil, false
	}

	return result, true
}

func NewHttpFormSliceBlankKey(values []HttpFormPair) (*HttpFormSlice, bool) {

	results := make([]HttpFormPair, 0, len(values))

	for _, value := range values {

		if len(value.Key) == 0 {

			return nil, false
		}

		if value.Key[0] != "" {

			return nil, false
		}

		results = append(results, HttpFormPair{
			Key:   value.Key[1:],
			Value: value.Value,
		})
	}

	result := &HttpFormSlice{}
	for _, value := range results {
		parsed := NewHttpFormAuto([]HttpFormPair{value})
		result.values = append(result.values, parsed)
	}
	return result, true
}

func (this *HttpFormSlice) GetItem(key any) (container.GetAny, bool, error) {

	switch asserted := key.(type) {

	case string:

		intKey, err := strconv.Atoi(asserted)
		if err == nil {
			return this.GetItem(intKey)
		}

		// treat as attempting to access non existance key
		return nil, false, nil

	case int:

		if asserted < len(this.values) {

			return this.values[asserted], true, nil
		}

		return nil, false, nil
	}

	return nil, false, errors2.NewKey(key, errors2.NewTypeFromValue(0, key))

}

func (this *HttpFormSlice) Iterate(yield func(int, container.GetAny) bool) {

	for key, value := range this.values {
		if !yield(key, value) {
			return
		}
	}
}

func (this *HttpFormSlice) GetItemAny(key any) (any, bool, error) {

	return this.GetItem(key)

}

func (this *HttpFormSlice) IterateAny(yield func(any, any) bool) {

	this.Iterate(func(s int, get container.GetAny) bool {
		return yield(s, get)
	})
}

func (this *HttpFormSlice) IsEmpty() bool {

	return len(this.values) == 0
}

func (this *HttpFormSlice) GetAny() any {

	return this.Get()
}

func (this *HttpFormSlice) Get() []any {

	results := make([]any, 0, len(this.values))

	for _, value := range this.values {

		results = append(results, value.GetAny())
	}

	return results
}
