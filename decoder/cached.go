package decoder

import (
	"net/http"
	"sync"

	"github.com/elnormous/contenttype"
)

type Cached[Req any] struct {
	caches sync.Map
	decoder[Req]
}

func NewCached[Req any](decoders Decoder[Req]) *Cached[Req] {
	return &Cached[Req]{
		decoder: decoders,
	}

}

func (receiver *Cached[Req]) DecoderT() Decoder[Req] {

	return receiver.decoder
}

func (receiver *Cached[Req]) CacheKey(req *http.Request) (string, error) {

	mediaType, err := contenttype.GetMediaType(req)
	if err != nil {
		return "", err
	}

	return mediaType.MIME(), nil
}

func (receiver *Cached[Req]) FilterRequest(req *http.Request) (res Decoder[Req], err error) {

	var key string
	key, err = receiver.CacheKey(req)
	if err != nil {
		return nil, err
	}

	cached, ok := receiver.caches.Load(key)
	if ok {
		return cached.(Decoder[Req]), nil
	}

	res, _, err = FilterRequestT(receiver.decoder, req)
	if err != nil {
		return nil, err
	}

	receiver.caches.Store(key, res)
	return res, nil

}

func (receiver *Cached[Req]) Decode( /*rr decoder.Request,*/ req *http.Request, target Req) (res Req, err error) {

	var decs Decoder[Req]
	decs, err = receiver.FilterRequest(req)
	if err != nil {
		return
	}

	return decs.Decode( /*rr, */ req, target)
}
