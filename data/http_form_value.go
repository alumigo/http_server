package data

import (
	"github.com/alumigo/container"
)

func NewHttpFormValue(values []HttpFormPair) (result container.GetAny) {

	data := make([]any, 0, len(values))

	for _, value := range values {

		if len(value.Key) > 0 {

			continue
		}

		data = append(data, value.Value...)
	}

	return container.NewSliceStringKey(data)

}
