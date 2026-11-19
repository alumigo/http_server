package errors

import (
	"fmt"
	"net/http"
)

func IsUnsupportedAccept(err error) (instance *UnsupportedAccept, ok bool) {

	instance, ok = err.(*UnsupportedAccept)
	return
}

type UnsupportedAccept struct {
	Request *http.Request
}

func NewUnsupportedAccept(req *http.Request) *UnsupportedAccept {

	return &UnsupportedAccept{
		Request: req,
	}
}

func (this *UnsupportedAccept) Error() string {

	return fmt.Sprintf("Unsupported accept for: %s", this.Request.Header.Get("Accept"))
}
