package data

import (
	"testing"

	"github.com/alumigo/container"
	"github.com/stretchr/testify/assert"
)

func TestHttpFormAuto(t *testing.T) {

	tests := []struct {
		name   string
		param  []HttpFormPair
		result any
	}{
		{
			name:  "empty",
			param: []HttpFormPair{},
			result: &HttpFormMap{
				maps: map[string]container.GetAny{},
			},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			value := NewHttpFormAuto(tt.param)
			assert.Equal(t, tt.result, value)

		})
	}
}
