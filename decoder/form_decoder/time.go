package formdecoder

import (
	"reflect"
	"time"
)

func Time[Argument any](formats []string) (
	func(key string, args Argument) (time.Time, error),
	reflect.Type,
) {

	return func(key string, args Argument) (time.Time, error) {

		return TimeCallback[Argument](formats, key, args)

	}, reflect.TypeOf(time.Time{})
}

func TimeCallback[Argument any](formats []string, value string, args Argument) (time.Time, error) {

	var errs []error

	for _, format := range formats {

		result, err := time.Parse(format, value)
		if err != nil {
			errs = append(errs, err)
		}
		return result, nil
	}

	if len(errs) > 0 {
		// TODO BETTER ERROR
		return time.Time{}, errs[0]
	}

	return time.Time{}, nil
}
