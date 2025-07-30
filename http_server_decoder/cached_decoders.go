package http_server_decoder

import (
	"github.com/elnormous/contenttype"
	"net/http"
	"sync"
)

type CachedDecoders[Req any] struct {
	caches sync.Map
	decoders[Req]
}

func NewCachedDecoder[Req any](decoders []Decoder[Req]) *CachedDecoders[Req] {
	return &CachedDecoders[Req]{
		decoders: decoders,
	}

}

func (receiver *CachedDecoders[Req]) Decoders() []Decoder[Req] {

	return receiver.decoders
}

func (receiver *CachedDecoders[Req]) CacheKey(req *http.Request) (string, error) {

	mediaType, err := contenttype.GetMediaType(req)
	if err != nil {
		return "", err
	}

	return mediaType.MIME(), nil
}

func (receiver *CachedDecoders[Req]) FilterRequest(req *http.Request) (res []Decoder[Req], err error) {

	key, err := receiver.CacheKey(req)
	if err != nil {
		return nil, err
	}

	cached, ok := receiver.caches.Load(key)
	if ok {
		return cached.([]Decoder[Req]), nil
	}

	res, err = receiver.decoders.FilterRequest(req)
	if err != nil {
		return nil, err
	}

	receiver.caches.Store(key, res)
	return res, nil

}

func (receiver *CachedDecoders[Req]) Decode(req *http.Request, target Req) (res Req, err error) {

	var decs []Decoder[Req]
	decs, err = receiver.FilterRequest(req)
	if err != nil {
		return
	}

	return Decoders[Req](decs).Decode(req, target)
}
