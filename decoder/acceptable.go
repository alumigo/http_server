package decoder

import (
	"github.com/elnormous/contenttype"
	"net/http"
	"sync"
)

type AcceptableMediaType struct {
	caches   sync.Map
	decoders []contenttype.MediaType
}

func NewAcceptableMediaType(decoders []contenttype.MediaType) *AcceptableMediaType {
	return &AcceptableMediaType{
		decoders: decoders,
	}

}

func (receiver *AcceptableMediaType) CacheKey(req *http.Request) (string, error) {

	mediaType, err := contenttype.GetMediaType(req)
	if err != nil {
		return "", err
	}

	return mediaType.MIME(), nil
}

func (receiver *AcceptableMediaType) Decoder(req *http.Request) (*contenttype.MediaType, error) {

	key, err := receiver.CacheKey(req)
	if err != nil {
		return nil, err
	}

	cached, ok := receiver.caches.Load(key)
	if ok {
		return cached.(*contenttype.MediaType), nil
	}

	decoders := receiver.decoders

	if decoders != nil {

		var decoder *contenttype.MediaType
		decoder, err = MatchRequestMediaTypeContentType(decoders, req)

		if err != nil {
			return nil, err
		}

		receiver.caches.Store(key, decoder)
		return decoder, nil
	}

	return nil, err
}
