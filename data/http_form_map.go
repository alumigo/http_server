package data

import (
	"github.com/alumigo/container"
	errors2 "github.com/alumigo/errors"
)

type HttpFormMap struct {
	maps map[string]container.Get
}

func NewHttpFormMap(maps map[string]container.Get) *HttpFormMap {

	return &HttpFormMap{
		maps: maps,
	}
}

func (this *HttpFormMap) GetItemT(key string) (container.Get, bool, error) {

	value, ok := this.maps[key]
	return value, ok, nil
}

func (this *HttpFormMap) IterateT(yield func(string, container.Get) bool) {

	for key, value := range this.maps {
		if !yield(key, value) {
			return
		}
	}
}

func (this *HttpFormMap) GetItem(key any) (any, bool, error) {

	str, ok := key.(string)
	if !ok {
		return nil, false, errors2.NewTypeFromValue(str, key, nil)
	}

	return this.GetItemT(str)
}

func (this *HttpFormMap) Iterate(yield func(any, any) bool) {

	this.IterateT(func(s string, get container.Get) bool {
		return yield(s, get)
	})
}

func (this *HttpFormMap) IsEmpty() bool {

	return len(this.maps) == 0
}

func (this *HttpFormMap) Get() any {

	return this.GetT()
}

func (this *HttpFormMap) GetT() map[string]any {

	result := make(map[string]any)
	for key, value := range this.maps {
		result[key] = value.Get()
	}
	return result
}
