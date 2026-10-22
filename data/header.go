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

func (this *Header) SetAny(header any) error {

	switch value := header.(type) {

	case http.Header:
		this.header = value
		return nil

	case map[string][]string:
		for key, values := range value {
			_ = this.SetItem(key, values)
		}
		return nil

	case map[string]string:
		for key, values := range value {
			_ = this.SetItem(key, []string{values})
		}
		return nil
	}

	return errors.NewTypeFromValue(header, http.Header{})
}

func (this *Header) GetAny() any {

	return this.header
}

func (this *Header) Set(header http.Header) error {

	this.header = header
	return nil
}

func (this *Header) Get() http.Header {

	return this.header
}

func (this *Header) SetItem(key string, values []string) error {

	_ = this.DeleteItem(key)
	_ = this.AddItem(key, values)
	return nil
}

func (this *Header) AddItem(key string, values []string) error {

	for _, value := range values {
		this.header.Add(key, value)
	}
	return nil
}

func (this *Header) assertKey(key any) (string, error) {

	asserted, ok := key.(string)
	if !ok {
		return "", errors.NewTypeFromValue(asserted, key)
	}

	return asserted, nil
}

func (this *Header) DeleteItemAny(key any) error {

	asserted, err := this.assertKey(key)
	if err != nil {
		return err
	}

	return this.DeleteItem(asserted)
}

func (this *Header) DeleteItem(key string) error {

	this.header.Del(key)
	return nil
}

func (this *Header) AddItemAny(key any, value any) error {

	assertedKey, ok := key.(string)
	if !ok {
		return errors.NewTypeFromValue(assertedKey, key)
	}

	switch asserted := value.(type) {

	case []string:
		return this.AddItem(assertedKey, asserted)

	case string:
		return this.AddItem(assertedKey, []string{asserted})

	default:
		return errors.NewTypeFromValue([]string{}, asserted)
	}
}

func (this *Header) SetItemAny(key any, value any) error {

	err := this.DeleteItemAny(key)
	if err != nil {
		return err
	}

	return this.AddItemAny(key, value)

}

func (this *Header) GetItemAny(key any) (any, bool, error) {

	assertedKey, ok := key.(string)
	if !ok {
		return nil, false, errors.NewTypeFromValue(assertedKey, key)
	}

	return this.GetItem(assertedKey)
}

func (this *Header) GetItem(key string) ([]string, bool, error) {

	values := this.header.Values(key)
	return values, len(values) > 0, nil
}

func (this *Header) IsEmpty() bool {

	return len(this.header) == 0
}

func (this *Header) Iterate(yield func(string, []string) bool) {

	for k, h := range this.header {

		if !yield(k, h) {
			return
		}
	}
}

func (this *Header) IterateAny(yield func(any, any) bool) {

	this.Iterate(func(a string, get []string) bool {
		return yield(a, get)
	})

}
