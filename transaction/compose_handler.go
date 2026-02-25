package transaction

import (
	"net/http"

	encoder2 "github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction/handler"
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
	// ParamHandler any,
] struct {
	Request  Req
	Response Res
	//Handler  handler.Handler[ParamHandler]
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody /*, ParamHandler*/]) RequestT() Req {

	return receiver.Request
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody /*, ParamHandler*/]) ResponseT() Res {

	return receiver.Response
}

//
//func (receiver *ComposeHandler[T, TransformerSchema, ReqBody, ResBody /*, ParamHandler*/]) HandleT(
//	reqHttp *http.Request,
//	rs http.ResponseWriter,
//	paramFn func(*handler.Param[ReqBody, ResBody]) ParamHandler,
//) error {
//
//	data, err := receiver.Request.HandleT(reqHttp)
//	if err != nil {
//		return err
//	}
//
//	encoder, resBody, err := receiver.Response.HandleT(reqHttp)
//	if err != nil {
//		return err
//	}
//
//	ctx := reqHttp.Context()
//
//	param := &handler.Param[ReqBody, ResBody]{
//		Request:  data,
//		Response: resBody,
//		Context:  ctx,
//	}
//	//resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)
//
//	callResult := paramFn(param)
//	//if receiver.Handler != nil {
//	err = receiver.Handler(callResult)
//	if err != nil {
//		return err
//	}
//	//}
//
//	parameter := encoder2.Parameter[ResBody]{
//		Request:     reqHttp,
//		StatusCode:  receiver.Response.Status(),
//		Data:        param.Response,
//		Context:     param.Context,
//		Writer:      rs,
//		ContentType: encoder.MediaType,
//	}
//
//	status := receiver.Response.Status()
//	if status > 0 {
//		rs.WriteHeader(status)
//	}
//
//	for _, value := range encoder.TransformerEncoder {
//		err = value.EncodeT(parameter)
//		if err != nil {
//			return err
//		}
//	}
//	return nil
//}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody /*, ParamHandler*/]) PostHandle(
	reqHttp *http.Request,
	rs http.ResponseWriter,
	//paramFn func(*handler.Param[ReqBody, ResBody]) ParamHandler,
	p *ComposeHandlerPreResult[ReqBody, ResBody],
) error {

	//data, err := receiver.Request.HandleT(reqHttp)
	//if err != nil {
	//	return err
	//}
	//
	//encoder, resBody, err := receiver.Response.HandleT(reqHttp)
	//if err != nil {
	//	return err
	//}
	//
	//ctx := reqHttp.Context()
	//
	//param := &handler.Param[ReqBody, ResBody]{
	//	Request:  data,
	//	Response: resBody,
	//	Context:  ctx,
	//}
	////resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)
	//
	//callResult := paramFn(param)
	////if receiver.Handler != nil {
	//err = receiver.Handler(callResult)
	//if err != nil {
	//	return err
	//}
	////}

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

	for _, value := range p.Encoder.Encoder {
		err := value.EncodeT(parameter)
		if err != nil {
			return err
		}
	}
	return nil
}

func (receiver *ComposeHandler[Req, Res, ReqBody, ResBody /*, ParamHandler*/]) PreHandle(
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
