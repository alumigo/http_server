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

	encoders := this.Transaction.Encoder()

	result := make([]encoder.EncoderAny, 0, len(encoders))
	for i := range encoders {
		result = append(result, encoders[i])
	}

	return result
}
