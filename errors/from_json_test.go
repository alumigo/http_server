package http_server_errors

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestJsonError(t *testing.T) {

	type Value struct {
		Data uint
	}

	tests := []struct {
		name    string
		payload string
		target  any
		result  any
		err     func(error) error
	}{
		{
			name: "wrong type",
			payload: `
			{
				"data" : "1"
			}`,
			target: &Value{},
			err: func(err error) error {
				return &Decoder{
					Fields:   []string{"data"},
					Code:     CodeJsonInvalidValueType,
					Previous: err.(*Decoder).Previous,
				}
			},
		},
		{
			name: "bad format",
			payload: `
			{
				"data" : "1"
			`,
			target: &Value{},
			err: func(err error) error {
				return &Decoder{
					Fields:   []string{},
					Code:     CodeJsonTargetType,
					Previous: err.(*Decoder).Previous,
				}
			},
		},
		{
			name: "invalid target format",
			payload: `
			{
				"data" : 1
			}`,
			target: nil,
			err: func(err error) error {
				return &Decoder{
					Fields:   []string{},
					Code:     CodeJsonInvalidSyntax,
					Previous: err.(*Decoder).Previous,
				}
			},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			err := json.Unmarshal([]byte(tt.payload), tt.target)

			if tt.err == nil {

				assert.Equal(t, tt.target, tt.result)

			} else {
				err = FromJson(err)
				testError := tt.err(err)
				assert.Error(t, testError)
				assert.Equal(t, err, testError)
			}
		})
	}
}
