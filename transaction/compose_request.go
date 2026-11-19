package transaction

import (
	"github.com/alumigo/function"
)

type ComposeRequest[R any] struct {
	request function.Factory[R]
}

func (this *ComposeRequest[Data]) SetRequest(body function.Factory[Data]) {

	this.request = body
}

func (this *ComposeRequest[Data]) Request() (body Data) {

	if this.request != nil {

		body = this.request()
	}

	return
}
