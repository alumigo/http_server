package decoder

import (
	"github.com/elnormous/contenttype"
	"net/http"
	"sync"
)

type Acceptable[Req any] struct {
	caches   sync.Map
	decoders []Decoder[Req]
}

func NewAcceptable[Req any](decoders []Decoder[Req]) *Acceptable[Req] {
	return &Acceptable[Req]{
		decoders: decoders,
	}

}

func (receiver *Acceptable[Req]) CacheKey(req *http.Request) (string, error) {

	mediaType, err := contenttype.GetMediaType(req)
	if err != nil {
		return "", err
	}

	return mediaType.MIME(), nil
}

func (receiver *Acceptable[Req]) Decoder(req *http.Request) ([]Decoder[Req], error) {

	key, err := receiver.CacheKey(req)
	if err != nil {
		return nil, err
	}

	cached, ok := receiver.caches.Load(key)
	if ok {
		return cached.([]Decoder[Req]), nil
	}

	decoders := receiver.decoders

	if decoders != nil {

		decoders, err = MatchRequestMediaType(decoders, req)

		if err != nil {
			return nil, err
		}

		receiver.caches.Store(key, decoders)
		return decoders, nil
	}

	return nil, err
}
