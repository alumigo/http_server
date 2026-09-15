package data

import (
	"strconv"

	"github.com/alumigo/container"
	errors2 "github.com/alumigo/errors"
)

type HttpFormSlice struct {
	slice []container.Get
}

func NewHttpFormSlice(maps []container.Get) *HttpFormSlice {

	return &HttpFormSlice{
		slice: maps,
	}
}

func (this *HttpFormSlice) GetItemT(key string) (container.Get, bool, error) {

	k, err := strconv.Atoi(key)
	if err != nil {
		return nil, false, nil
	}

	if k < len(this.slice) {
		return this.slice[k], true, nil
	}

	return nil, false, nil
}

func (this *HttpFormSlice) IterateT(yield func(string, container.Get) bool) {

	for key, value := range this.slice {
		if !yield(strconv.Itoa(key), value) {
			return
		}
	}
}

func (this *HttpFormSlice) GetItem(key any) (any, bool, error) {

	asserted, ok := key.(string)
	if !ok {
		return nil, false, errors2.NewTypeFromValue(asserted, key, nil)
	}

	return this.GetItemT(asserted)
}

func (this *HttpFormSlice) Iterate(yield func(any, any) bool) {

	this.IterateT(func(s string, get container.Get) bool {
		return yield(s, get)
	})
}

func (this *HttpFormSlice) IsEmpty() bool {

	return len(this.slice) == 0
}

func (this *HttpFormSlice) Get() any {

	return this.GetT()
}

func (this *HttpFormSlice) GetT() []any {

	results := make([]any, len(this.slice))

	for i, value := range this.slice {

		results[i] = value.Get()
	}

	return results
}
