package data

import (
	"strconv"

	"github.com/alumigo/container"
	errors2 "github.com/alumigo/errors"
)

//var _ = func() GetT[[]any] {
//	return &HttpFormSliceItem{}
//}()
//var _ = func() MapGetT[string, any] {
//	return &HttpFormSliceItem{}
//}()

type HttpFormSliceItem struct {
	*container.Slice[[]any, any]
}

func NewFormSliceItem(slices []any) *HttpFormSliceItem {

	return &HttpFormSliceItem{
		Slice: container.NewSlice[[]any](slices),
	}
}

func (this *HttpFormSliceItem) IterateT(yield func(string, any) bool) {

	this.Slice.IterateT(func(i int, a any) bool {

		return yield(strconv.Itoa(i), a)
	})

}
func (this *HttpFormSliceItem) Iterate(yield func(any, any) bool) {

	this.Slice.Iterate(func(i any, a any) bool {
		return yield(i, a)
	})
}

func (this *HttpFormSliceItem) GetItemT(key string) (any, bool, error) {

	kInt, err := strconv.Atoi(key)
	if err != nil {
		return nil, false, nil
	}

	return this.Slice.GetItemT(kInt)
}

func (this *HttpFormSliceItem) GetItem(key any) (any, bool, error) {

	switch asserted := key.(type) {

	case string:

		return this.GetItemT(asserted)

	case int:

		return this.Slice.GetItemT(asserted)

	default:
		return nil, false, errors2.NewTypeFromValue("", key, nil)
	}

}
