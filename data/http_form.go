package data

import (
	"github.com/alumigo/container"
)

func NewHttpForm(affixes *HttpAffixes, value map[string][]any) container.GetAny {

	pairs := make([]HttpFormPair, 0, len(value))

	for key, val := range value {

		pairs = append(pairs, HttpFormPair{
			Key:   affixes.Split(key),
			Value: val,
		})
	}

	return NewHttpFormAuto(pairs)
}
