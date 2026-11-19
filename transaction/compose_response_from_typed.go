package transaction

import (
	"github.com/alumigo/http_server/encoder"
)

type ComposeResponseFromTyped[Res any] struct {
	Transaction Response[Res]
}

func (this *ComposeResponseFromTyped[Res]) ResponseAny() any {

	return this.Transaction.Response()
}

func (this *ComposeResponseFromTyped[Res]) EncoderAny() []encoder.EncoderAny {

	return encoder.ToEncodersAny(this.Transaction.Encoder())

}
