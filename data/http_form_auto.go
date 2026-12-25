package data

import (
	"github.com/alumigo/container"
)

func NewHttpFormAuto(value []HttpFormPair) (result container.GetAny) {

	var ok bool

	result, ok = NewHttpFormSlice(value)
	if ok {
		return result
	}

	result, ok = NewHttpFormMap(value)
	if ok {
		return result
	}

	return NewHttpFormValue(value)

}
