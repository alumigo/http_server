package http_server_decoders

import (
	"github.com/aeralia/http_server/decoder"
	"github.com/elnormous/contenttype"
	"net/http"
	"sync"
)

type Cached[Req any] struct {
	caches sync.Map
	decoders[Req]
}

func NewCached[Req any](decoders []http_server_decoder.Decoder[Req]) *Cached[Req] {
	return &Cached[Req]{
		decoders: decoders,
	}

}

func (receiver *Cached[Req]) Decoders() []http_server_decoder.Decoder[Req] {

	return receiver.decoders
}

func (receiver *Cached[Req]) CacheKey(req *http.Request) (string, error) {

	mediaType, err := contenttype.GetMediaType(req)
	if err != nil {
		return "", err
	}

	return mediaType.MIME(), nil
}

func (receiver *Cached[Req]) FilterRequest(req *http.Request) (res []http_server_decoder.Decoder[Req], err error) {

	key, err := receiver.CacheKey(req)
	if err != nil {
		return nil, err
	}

	cached, ok := receiver.caches.Load(key)
	if ok {
		return cached.([]http_server_decoder.Decoder[Req]), nil
	}

	res, err = receiver.decoders.FilterRequest(req)
	if err != nil {
		return nil, err
	}

	receiver.caches.Store(key, res)
	return res, nil

}

func (receiver *Cached[Req]) Decode(req *http.Request, target Req) (res Req, err error) {

	var decs []http_server_decoder.Decoder[Req]
	decs, err = receiver.FilterRequest(req)
	if err != nil {
		return
	}

	return Decoders[Req](decs).Decode(req, target)
}
