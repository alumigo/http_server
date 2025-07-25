package formdecoder

import (
	"reflect"
	"time"
)

func TimePointer[Argument any](formats []string) (
	func(key string, args Argument) (*time.Time, error),
	reflect.Type,
) {

	return func(key string, args Argument) (*time.Time, error) {

		result, err := TimeCallback[Argument](formats, key, args)
		if err != nil {
			return nil, err
		}

		return &result, err

	}, reflect.TypeOf(&time.Time{})
}
