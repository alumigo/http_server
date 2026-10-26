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
	Encoder *encoder2.EncodersAcceptableMediaTypeResult[Res]
}

type ComposeHandler[
	Req request.Handler[ReqBody],
	Res response.Response[ResBody],
	ReqBody any,
	ResBody any,
] struct {
	Requests  Req
	Responses Res
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody]) Request() Req {

	return receiver.Requests
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody]) Response() Res {

	return receiver.Responses
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody]) PreHandle(
	reqHttp *http.Request,
) (*ComposeHandlerPreResult[ReqBody, ResBody], error) {

	data, err := receiver.Requests.Handle(reqHttp)
	if err != nil {
		return nil, err
	}

	encoder, resBody, err := receiver.Responses.Handle(reqHttp)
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

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody]) PostHandle(
	reqHttp *http.Request,
	rs http.ResponseWriter,
	p *ComposeHandlerPreResult[ReqBody, ResBody],
) error {

	parameter := encoder2.Parameter[ResBody]{
		Request:     reqHttp,
		StatusCode:  receiver.Responses.Status(),
		Data:        p.Param.Response,
		Context:     p.Param.Context,
		Writer:      rs,
		ContentType: p.Encoder.MediaType,
	}

	//status := receiver.Responses.Status()
	//if parameter.StatusCode <= 0 {
	//	parameter.StatusCode = http.StatusOK
	//}

	err := p.Encoder.Encoder.Encode(parameter)
	if err != nil {
		return err
	}

	return nil
}
