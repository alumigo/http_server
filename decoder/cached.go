package decoder

import (
	"net/http"
	"sync"

	"github.com/elnormous/contenttype"
)

type Cached[Req any] struct {
	caches sync.Map
	decodersT[Req]
}

func NewCached[Req any](decoders []DecoderT[Req]) *Cached[Req] {
	return &Cached[Req]{
		decodersT: decoders,
	}

}

func (receiver *Cached[Req]) Decoders() []DecoderT[Req] {

	return receiver.decodersT
}

func (receiver *Cached[Req]) CacheKey(req *http.Request) (string, error) {

	mediaType, err := contenttype.GetMediaType(req)
	if err != nil {
		return "", err
	}

	return mediaType.MIME(), nil
}

func (receiver *Cached[Req]) FilterRequest(req *http.Request) (res DecoderT[Req], err error) {

	var key string
	key, err = receiver.CacheKey(req)
	if err != nil {
		return nil, err
	}

	cached, ok := receiver.caches.Load(key)
	if ok {
		return cached.(DecoderT[Req]), nil
	}

	//res, err = receiver.decodersT.FilterRequest(req)
	res, _, err = FilterRequestT(receiver.decodersT, req)
	if err != nil {
		return nil, err
	}

	receiver.caches.Store(key, res)
	return res, nil

}

func (receiver *Cached[Req]) DecodeT( /*rr decoder.Request,*/ req *http.Request, target Req) (res Req, err error) {

	var decs DecoderT[Req]
	decs, err = receiver.FilterRequest(req)
	if err != nil {
		return
	}

	return decs.DecodeT( /*rr, */ req, target)
}
