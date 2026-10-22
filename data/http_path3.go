package data

import (
	"net/http"
	"strings"

	"github.com/alumigo/container"
)

type HttpPath3 struct {
	req *http.Request
	container.ComposeGetItemFromTyped[string, string]
	container.ComposeGetFromTyped[container.MapContainer[string, string]]
	container.ComposeIterateKeyValueFromTyped[string, string]
}

func NewHttpPath3(req *http.Request) *HttpPath3 {

	result := &HttpPath3{
		req: req,
	}
	result.ComposeGetItemFromTyped.MapGet = result
	result.ComposeGetFromTyped.Get = result
	result.ComposeIterateKeyValueFromTyped.IterateKeyValue = result

	return result
}

func (h *HttpPath3) GetItem(key string) (string, bool, error) {

	value := h.req.PathValue(key)
	if value == "" {
		return "", false, nil
	}

	return value, true, nil

}

func (h *HttpPath3) split(path string) []string {

	paths := strings.Split(path, "/")
	if paths[0] == "" {
		paths = paths[1:]
	}
	return paths
}

func (h *HttpPath3) unpack(key string) (string, bool) {

	result, ok := strings.CutPrefix(key, "{")
	if !ok {
		return "", false
	}

	return strings.CutSuffix(result, "}")
}

func (h *HttpPath3) Iterate(yield func(string, string) bool) {

	value := h.Get()

	for k, v := range value.Iterate {

		if !yield(k, v) {
		}
	}
}

func (h *HttpPath3) Get() container.MapContainer[string, string] {

	patterns := h.split(h.req.Pattern)
	paths := h.split(h.req.RequestURI)

	containers := container.NewMap[string, string](nil)

	for i, pattern := range patterns {
		if len(paths) < i {
			break
		}
		if pattern == paths[i] {
			continue
		}

		unpacked, ok := h.unpack(pattern)
		if ok {
			_ = containers.SetItem(unpacked, paths[i])
		}
	}

	return containers
}
