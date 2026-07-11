package decoder

import (
	"net/http"
	"sync"

	"github.com/elnormous/contenttype"
)

type Cached[Req any] struct {
	caches sync.Map
	decoders[Req]
}

func NewCached[Req any](decoders []DecoderT[Req]) *Cached[Req] {
	return &Cached[Req]{
		decoders: decoders,
	}

}

func (receiver *Cached[Req]) Decoders() []DecoderT[Req] {

	return receiver.decoders
}

func (receiver *Cached[Req]) CacheKey(req *http.Request) (string, error) {

	mediaType, err := contenttype.GetMediaType(req)
	if err != nil {
		return "", err
	}

	return mediaType.MIME(), nil
}

func (receiver *Cached[Req]) FilterRequest(req *http.Request) (res []DecoderT[Req], err error) {

	var key string
	key, err = receiver.CacheKey(req)
	if err != nil {
		return nil, err
	}

	cached, ok := receiver.caches.Load(key)
	if ok {
		return cached.([]DecoderT[Req]), nil
	}

	res, err = receiver.decoders.FilterRequest(req)
	if err != nil {
		return nil, err
	}

	receiver.caches.Store(key, res)
	return res, nil

}

func (receiver *Cached[Req]) Decode( /*rr decoder.Request,*/ req *http.Request, target Req) (res Req, err error) {

	var decs []DecoderT[Req]
	decs, err = receiver.FilterRequest(req)
	if err != nil {
		return
	}

	return Decoders[Req](decs).Decode( /*rr, */ req, target)
}
