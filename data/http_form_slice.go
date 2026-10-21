package data

import (
	"strconv"

	"github.com/alumigo/container"
	errors2 "github.com/alumigo/errors"
)

type HttpFormSlice struct {
	slice []container.GetAny
}

func NewHttpFormSlice(maps []container.GetAny) *HttpFormSlice {

	return &HttpFormSlice{
		slice: maps,
	}
}

func (this *HttpFormSlice) GetItem(key string) (container.GetAny, bool, error) {

	k, err := strconv.Atoi(key)
	if err != nil {
		return nil, false, nil
	}

	if k < len(this.slice) {
		return this.slice[k], true, nil
	}

	return nil, false, nil
}

func (this *HttpFormSlice) Iterate(yield func(string, container.GetAny) bool) {

	for key, value := range this.slice {
		if !yield(strconv.Itoa(key), value) {
			return
		}
	}
}

func (this *HttpFormSlice) GetItemAny(key any) (any, bool, error) {

	asserted, ok := key.(string)
	if !ok {
		return nil, false, errors2.NewTypeFromValue(asserted, key)
	}

	return this.GetItem(asserted)
}

func (this *HttpFormSlice) IterateAny(yield func(any, any) bool) {

	this.Iterate(func(s string, get container.GetAny) bool {
		return yield(s, get)
	})
}

func (this *HttpFormSlice) IsEmpty() bool {

	return len(this.slice) == 0
}

func (this *HttpFormSlice) GetAny() any {

	return this.Get()
}

func (this *HttpFormSlice) Get() []any {

	results := make([]any, len(this.slice))

	for i, value := range this.slice {

		results[i] = value.GetAny()
	}

	return results
}
