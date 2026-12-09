package transaction

import (
	"github.com/alumigo/function"
)

type ComposeData[R any] struct {
	data function.Factory[R]
}

func (this *ComposeData[Data]) SetData(body function.Factory[Data]) {

	this.data = body
}

func (this *ComposeData[Data]) Data() (body Data) {

	if this.data != nil {

		body = this.data()
	}

	return
}
