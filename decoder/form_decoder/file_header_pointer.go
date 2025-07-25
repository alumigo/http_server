package formdecoder

import (
	"errors"
	"mime/multipart"
	"reflect"
)

func FileHeaderPointer() (
	func(key string, args map[string]*multipart.FileHeader) (*multipart.FileHeader, error),
	reflect.Type,
) {

	return FileHeaderPointerCallback, reflect.TypeOf(&multipart.FileHeader{})
}

func FileHeaderPointerCallback(key string, args map[string]*multipart.FileHeader) (*multipart.FileHeader, error) {

	header, ok := args[key]
	if !ok {
		return nil, errors.New("TODO missing required file")
	}

	return header, nil
}
