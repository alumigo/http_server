package data

import (
	"net/url"

	"github.com/gookit/goutil/arrutil"
)

func UrlValue(values url.Values) map[string][]any {

	result := make(map[string][]any, len(values))

	for k, v := range values {
		result[k] = arrutil.Map(v, func(input string) (any, bool) {
			return input, true
		})
	}

	return result
}
