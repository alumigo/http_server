package transaction

import (
	"github.com/alumigo/http_server/decoder"
)

type ComposeRequestFromTyped[Req any] struct {
	Transaction Request[Req]
}

func (this *ComposeRequestFromTyped[Req]) RequestAny() any {

	return this.Transaction.Request()
}

func (this *ComposeRequestFromTyped[Req]) DecoderAny() []decoder.DecoderAny {

	decoders := this.Transaction.Decoder()

	result := make([]decoder.DecoderAny, 0, len(decoders))
	for i := range decoders {
		result = append(result, decoders[i])
	}

	return result
}
