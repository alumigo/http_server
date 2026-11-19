package errors

import (
	"fmt"
	"net/http"
)

func IsUnsupportedContentType(err error) (instance *UnsupportedContentType, ok bool) {

	instance, ok = err.(*UnsupportedContentType)
	return
}

type UnsupportedContentType struct {
	Request *http.Request
}

func NewUnsupportedContentType(req *http.Request) *UnsupportedContentType {

	return &UnsupportedContentType{
		Request: req,
	}
}

func (this *UnsupportedContentType) Error() string {

	return fmt.Sprintf("Unsupported content type for: %s", this.Request.Header.Get("Content-Type"))
}
