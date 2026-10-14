package transaction

import (
	"net/http"

	encoder2 "github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction/handler"
)

type ComposeHandlerPreResult[Req any, Res any] struct {
	Param   handler.Param[Req, Res]
	Encoder *encoder2.EncodersAcceptableMediaTypeResultT[Res]
}

type ComposeHandler[
	Req request.HandlerT[ReqBody],
	Res response.ResponseT[ResBody],
	ReqBody any,
	ResBody any,
] struct {
	Request  Req
	Response Res
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody]) RequestT() Req {

	return receiver.Request
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody]) ResponseT() Res {

	return receiver.Response
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody]) PostHandle(
	reqHttp *http.Request,
	rs http.ResponseWriter,
	p *ComposeHandlerPreResult[ReqBody, ResBody],
) error {

	parameter := encoder2.Parameter[ResBody]{
		Request:     reqHttp,
		StatusCode:  receiver.Response.Status(),
		Data:        p.Param.Response,
		Context:     p.Param.Context,
		Writer:      rs,
		ContentType: p.Encoder.MediaType,
	}

	status := receiver.Response.Status()
	if status > 0 {
		rs.WriteHeader(status)
	}

	//for _, value := range p.Encoder.Encoder {
	err := p.Encoder.Encoder.EncodeT(parameter)
	if err != nil {
		return err
	}
	//}
	return nil
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody]) PreHandle(
	reqHttp *http.Request,
) (*ComposeHandlerPreResult[ReqBody, ResBody], error) {

	data, err := receiver.Request.HandleT(reqHttp)
	if err != nil {
		return nil, err
	}

	encoder, resBody, err := receiver.Response.HandleT(reqHttp)
	if err != nil {
		return nil, err
	}

	ctx := reqHttp.Context()

	return &ComposeHandlerPreResult[ReqBody, ResBody]{
		Param: handler.Param[ReqBody, ResBody]{
			Request:  data,
			Response: resBody,
			Context:  ctx,
		},
		Encoder: encoder,
	}, nil
}
