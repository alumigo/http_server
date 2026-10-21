package data

import (
	"github.com/alumigo/container"
	"github.com/alumigo/errors"

	"reflect"
)

type HttpPath struct {
	path map[string]string
}

func NewHttpPath(req map[string]string) *HttpPath {

	return &HttpPath{
		path: req,
	}
}

func (h *HttpPath) GetItemAny(key any) (any, bool, error) {

	return h.GetItemT(key)
}

func (h *HttpPath) GetItemT(key any) (container.GetAny, bool, error) {

	k, ok := key.(string)
	if !ok {
		return nil, false, errors.NewType(reflect.TypeOf(""), reflect.TypeOf(k))
	}

	result := h.path[k]
	if len(result) == 0 {
		return nil, false, nil
	}

	return container.NewValue(result), true, nil

}

func (h *HttpPath) IterateAny(yield func(any, any) bool) {

	for k, v := range h.path {
		yield(k, v)
	}
}

func (h *HttpPath) IsEmpty() bool {

	//return false

	return len(h.path) == 0
}

func (h *HttpPath) GetAny() any {

	//return nil
	return h.path
}
