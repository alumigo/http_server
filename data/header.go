package data

import (
	"github.com/alumigo/errors"

	"net/http"
)

type Header struct {
	header http.Header
}

func NewHeader(header http.Header) *Header {

	result := &Header{header: header}
	return result
}

func (this *Header) Set(header any) error {

	switch value := header.(type) {

	case http.Header:
		this.header = value
		return nil

	case map[string][]string:
		this.header = value
		return nil

	case map[string]string:
		for key, values := range value {
			this.header[key] = []string{values}
		}
		return nil
	}

	return errors.NewTypeFromValue(header, http.Header{}, nil)
}

func (this *Header) Get() any {

	return this.header
}

func (this *Header) SetT(header http.Header) error {

	this.header = header
	return nil
}

func (this *Header) GetT() http.Header {

	return this.header
}

func (this *Header) SetItemT(key string, value []string) error {

	this.header[key] = value
	return nil
}

func (this *Header) SetItem(key any, value any) error {

	assertedKey, ok := key.(string)
	if !ok {
		return errors.NewTypeFromValue(assertedKey, key, nil)
	}

	switch asserted := value.(type) {

	case []string:
		return this.SetItemT(assertedKey, asserted)

	case string:
		return this.SetItemT(assertedKey, []string{asserted})

	default:
		return errors.NewTypeFromValue([]string{}, asserted, nil)
	}

}

func (this *Header) GetItem(key any) (any, bool, error) {

	assertedKey, ok := key.(string)
	if !ok {
		return nil, false, errors.NewTypeFromValue(assertedKey, key, nil)
	}

	return this.GetItemT(assertedKey)
}

func (this *Header) GetItemT(key string) ([]string, bool, error) {

	values, ok := this.header[key]
	return values, ok, nil
}

func (this *Header) IsEmpty() bool {

	return len(this.header) == 0
}

func (this *Header) IterateT(yield func(string, []string) bool) {

	for k, h := range this.header {

		if !yield(k, h) {
			return
		}
	}
}

func (this *Header) Iterate(yield func(any, any) bool) {

	this.IterateT(func(a string, get []string) bool {
		return yield(a, get)
	})

}
