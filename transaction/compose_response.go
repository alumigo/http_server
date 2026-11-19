package transaction

import (
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/encoder"
)

type ComposeResponse[Data any] struct {
	response function.Factory[Data]

	encoder []encoder.Encoder[Data]

	bodyEncoder   *encoder.Acceptable[Data]
	headerEncoder *encoder.Acceptable[Data]

	//hasBodyEncoder bool
}

func (this *ComposeResponse[Data]) SetResponse(response function.Factory[Data]) {

	this.response = response

}

func (this *ComposeResponse[Data]) Response() (body Data) {

	if this.response != nil {
		body = this.response()
	}

	return
}
