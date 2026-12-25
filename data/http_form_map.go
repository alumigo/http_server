package data

import (
	"github.com/alumigo/container"
	errors2 "github.com/alumigo/errors"
)

type HttpFormMap struct {
	maps map[string]container.GetAny
}

func NewHttpFormMap(values []HttpFormPair) (*HttpFormMap, bool) {

	result := &HttpFormMap{
		maps: make(map[string]container.GetAny, len(values)),
	}

	buffer := make(map[string][]HttpFormPair, len(values))

	for _, pair := range values {

		if len(pair.Key) == 0 {
			return result, false
		}

		buffer[pair.Key[0]] = append(buffer[pair.Key[0]], HttpFormPair{
			Key:   pair.Key[1:],
			Value: pair.Value,
		})
	}

	for key, pair := range buffer {

		res := NewHttpFormAuto(pair)
		result.maps[key] = res
	}

	return result, true
}

func (this *HttpFormMap) GetItem(key string) (container.GetAny, bool, error) {

	value, ok := this.maps[key]
	return value, ok, nil
}

func (this *HttpFormMap) Iterate(yield func(string, container.GetAny) bool) {

	for key, value := range this.maps {
		if !yield(key, value) {
			return
		}
	}
}

func (this *HttpFormMap) GetItemAny(key any) (any, bool, error) {

	str, ok := key.(string)
	if !ok {
		return nil, false, errors2.NewTypeFromValue(str, key)
	}

	return this.GetItem(str)
}

func (this *HttpFormMap) IterateAny(yield func(any, any) bool) {

	this.Iterate(func(s string, get container.GetAny) bool {
		return yield(s, get)
	})
}

func (this *HttpFormMap) IsEmpty() bool {

	return len(this.maps) == 0
}

func (this *HttpFormMap) GetAny() any {

	return this.Get()
}

func (this *HttpFormMap) Get() map[string]any {

	result := make(map[string]any)
	for key, value := range this.maps {
		result[key] = value.GetAny()
	}
	return result
}
