package transaction

import (
	"net/http"

	encoder2 "github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/handler"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type ComposeHandler[
	Req request.HandlerT[ReqBody],
	Res response.ResponseT[ResBody],
	ReqBody any,
	ResBody any,
	ParamHandler any,
] struct {
	Request  Req
	Response Res
	Handler  handler.Handler[ParamHandler]
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody, ParamHandler]) RequestT() Req {

	return receiver.Request
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody, ParamHandler]) ResponseT() Res {

	return receiver.Response
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody, ParamHandler]) HandleT(
	reqHttp *http.Request,
	rs http.ResponseWriter,
	paramFn func(*handler.Param[ReqBody, ResBody]) ParamHandler,
) error {

	data, err := receiver.Request.HandleT(reqHttp)
	if err != nil {
		return err
	}

	encoder, resBody, err := receiver.Response.HandleT(reqHttp)
	if err != nil {
		return err
	}

	ctx := reqHttp.Context()

	param := &handler.Param[ReqBody, ResBody]{
		Request:  data,
		Response: resBody,
		Context:  ctx,
	}
	//resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)

	callResult := paramFn(param)
	if receiver.Handler != nil {
		err = receiver.Handler(callResult)
		if err != nil {
			return err
		}
	}

	parameter := encoder2.Parameter[ResBody]{
		Request:     reqHttp,
		StatusCode:  receiver.Response.Status(),
		Data:        param.Response,
		Context:     param.Context,
		Writer:      rs,
		ContentType: encoder.MediaType,
	}

	for _, value := range encoder.Encoder {
		err = value.EncodeT(parameter)
		if err != nil {
			return err
		}
	}
	return nil
}
