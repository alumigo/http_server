package transaction

import (
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type WrapTransaction[Req any, Res any] struct {
	ComposeTransactionT[Req, Res]
}

// func (this *WrapTransaction[Req, TransformerSchema]) Handle() request.Request {
//
//		return this.HandleT()
//	}
func (this *WrapTransaction[Req, Res]) Request() request.Request {

	return this.RequestT()
}

func (this *WrapTransaction[Req, Res]) Response() response.Response {

	return this.ResponseT()

}
