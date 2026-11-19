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

	return decoder.ToDecodersAny(this.Transaction.Decoder())

}
