package http_server_errors

import (
	"encoding/json"
	"strings"
)

func FromJson(err error) *Decoder {

	if err == nil {
		return nil
	}

	decoder := &Decoder{
		Fields:   []string{},
		Previous: err,
	}

	switch errorType := err.(type) {

	case *json.UnmarshalTypeError:
		decoder.Fields = strings.Split(errorType.Field, ".")
		decoder.Code = CodeJsonInvalidValueType
		return decoder

	case *json.InvalidUnmarshalError:
		decoder.Code = CodeJsonTargetType
		return decoder

	case *json.SyntaxError:
		decoder.Code = CodeJsonInvalidSyntax
		return decoder

	default:
		return decoder
	}
}
