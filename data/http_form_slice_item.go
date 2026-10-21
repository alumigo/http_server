package data

import (
	"strconv"

	"github.com/alumigo/container"
	errors2 "github.com/alumigo/errors"
)

type HttpFormSliceItem struct {
	*container.Slice[[]any, any]
}

func NewFormSliceItem(slices []any) *HttpFormSliceItem {

	return &HttpFormSliceItem{
		Slice: container.NewSlice[[]any](slices),
	}
}

func (this *HttpFormSliceItem) Iterate(yield func(string, any) bool) {

	this.Slice.Iterate(func(i int, a any) bool {

		return yield(strconv.Itoa(i), a)
	})

}
func (this *HttpFormSliceItem) IterateAny(yield func(any, any) bool) {

	this.Slice.IterateAny(func(i any, a any) bool {
		return yield(i, a)
	})
}

func (this *HttpFormSliceItem) GetItem(key string) (any, bool, error) {

	kInt, err := strconv.Atoi(key)
	if err != nil {
		return nil, false, nil
	}

	return this.Slice.GetItem(kInt)
}

func (this *HttpFormSliceItem) GetItemAny(key any) (any, bool, error) {

	switch asserted := key.(type) {

	case string:

		return this.GetItem(asserted)

	case int:

		return this.Slice.GetItem(asserted)

	default:
		return nil, false, errors2.NewTypeFromValue("", key)
	}

}
