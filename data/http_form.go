package data

import (
	"fmt"

	"github.com/alumigo/container"
	errors2 "github.com/alumigo/errors"
)

type HttpForm struct {
	children map[string]container.Get
	value    map[string][]any
	affix    *HttpAffixes
}

func NewHttpFrom2Map(
	affixes *HttpAffixes,
	value map[string][]any,
) *HttpForm {

	result := &HttpForm{
		value:    value,
		affix:    affixes,
		children: make(map[string]container.Get, len(value)),
	}

	return result
}

func (this *HttpForm) Get() any {

	values := make(map[string]any)
	for key, value := range this.IterateT {
		values[key] = value.Get()
	}

	return values
}

func (this *HttpForm) GetItemT(key string) (container.Get, bool, error) {

	value, ok := this.children[key]
	if ok {
		return value, value != nil, nil
	}

	sub := this.affix.Match(key, this.value)

	if sub.Slices != nil {

		this.children[key] = container.NewSliceStringKey(sub.Slices)
		return this.children[key], true, nil
	}

	if sub.Map != nil {

		clone := *this
		clone.value = sub.Map
		clone.children = make(map[string]container.Get, len(sub.Map))
		this.children[key] = &clone

		return this.children[key], true, nil
	}

	this.children[key] = nil
	return nil, false, nil

}

func (this *HttpForm) GetItem(key any) (any, bool, error) {

	str, ok := key.(string)
	if !ok {
		return nil, false, errors2.NewTypeFromValue(str, key, nil)
	}

	return this.GetItemT(str)
}

func (this *HttpForm) Iterate(yield func(any, any) bool) {

	this.IterateT(func(k string, v container.Get) bool {
		return yield(k, v)
	})

}

func (this *HttpForm) IterateT(yield func(string, container.Get) bool) {

	for _, k := range this.affix.Prefixes(this.value) {

		value, ok, err := this.GetItemT(k)
		if !ok {
			continue
		}
		if err != nil {
			// should not occur
			fmt.Println(err)
		}

		if !yield(k, value) {
			return
		}
	}
}
