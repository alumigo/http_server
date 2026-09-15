package transaction

import (
	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
)

type WrapTransaction[Req any, Res any] struct {
	ComposeTransactionT[Req, Res]
}

func (this *WrapTransaction[Req, Res]) Request() request.Request {

	return this.RequestT()
}

func (this *WrapTransaction[Req, Res]) Response() response.Response {

	return this.ResponseT()

}
