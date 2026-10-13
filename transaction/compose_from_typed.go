package transaction

import (
	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
)

type ComposeFromTyped[Req any, Res any] struct {
	ComposeTransactionT[Req, Res]
}

func (this *ComposeFromTyped[Req, Res]) Request() request.Request {

	return this.RequestT()
}

func (this *ComposeFromTyped[Req, Res]) Response() response.Response {

	return this.ResponseT()

}
