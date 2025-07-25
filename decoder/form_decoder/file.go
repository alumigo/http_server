package formdecoder

import (
	"fmt"
	"mime/multipart"
	"reflect"
)

func File() (
	func(key string, args map[string]*multipart.FileHeader) (multipart.File, error),
	reflect.Type,
) {

	return FileCallback, reflect.TypeOf((*multipart.File)(nil)).Elem()
}

func FileCallback(key string, args map[string]*multipart.FileHeader) (multipart.File, error) {

	header, err := FileHeaderPointerCallback(key, args)
	if err != nil {
		return nil, err
	}

	file, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("TODO failed to open uploaded file")
	}

	return file, nil

}
