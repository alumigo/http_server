package request

import (
	"github.com/aeralia/factory/factory"
	"github.com/aeralia/http_server/decoder"
	"github.com/aeralia/http_server/http_server_source"
	"github.com/samber/lo"
	"net/http"
)

type StdOption[Data any] struct {
	Method   string
	Path     string
	Body     factory.Factory[Data]
	Decoders []decoder.Decoder[Data]
}

type Std[Data any] struct {
	method string
	path   string
	body   factory.Factory[Data]
	//decoders       []decoder.Decoder[Data]
	decoders *decoder.CachedDecoders[Data]
	//acceptable     *decoder.Acceptable[Data]
	hasBodyDecoder bool
}

func NewStd[Data any](
	option StdOption[Data],
) *Std[Data] {

	return NewStdParam[Data](
		option.Method,
		option.Path,
		option.Body,
		option.Decoders,
	)
}

func NewStdParam[Data any](
	method string,
	path string,
	body factory.Factory[Data],
	decoders []decoder.Decoder[Data],
) *Std[Data] {

	result := &Std[Data]{}
	result.SetBody(body)
	result.SetDecoders(decoders)
	result.SetPath(path)
	result.SetMethod(method)
	return result
}

func (receiver *Std[Data]) SetDecoders(decoders []decoder.Decoder[Data]) {

	data := receiver.Body()
	for _, Decoder := range decoders {
		Decoder.Initialize(data)
	}

	receiver.decoders = decoder.NewCachedDecoder(decoders)
	//receiver.decoders = decoder.NewAcceptable[Data](decoders)
	receiver.hasBodyDecoder = lo.FindOrElse[decoder.Decoder[Data]](decoders, nil, func(item decoder.Decoder[Data]) bool {
		return item.Source() == http_server_source.Body
	}) != nil

}

func (receiver *Std[Data]) Decoders() []decoder.Decoder[Data] {

	return receiver.decoders.Decoders()
}

func (receiver *Std[Data]) SetBody(body factory.Factory[Data]) {

	receiver.body = body
}

func (receiver *Std[Data]) Body() Data {

	return receiver.body.New()
}

func (receiver *Std[Body]) SetMethod(method string) {

	receiver.method = method
}

func (receiver *Std[Body]) Method() string {

	return receiver.method
}

func (receiver *Std[Body]) SetPath(path string) {

	receiver.path = path
}

func (receiver *Std[Body]) Path() string {

	return receiver.path
}

func (receiver *Std[Req]) Handle(req *http.Request) (result Req, err error) {

	result = receiver.Body()

	result, err = receiver.decoders.Decode(req, result)
	if err != nil {
		return
	}

	return

	//return decoder.Decodes(decoders, req, data)
}
