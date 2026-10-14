package decoder

//
//type ComposeFilterRequest[Target any] struct {
//	DecoderT[Target]
//}
//
//func (this ComposeFilterRequest[Target]) MatchRequest(req *http.Request) (Decoder, error) {
//
//	return this.MatchRequestT(req)
//}
//
//func (this ComposeFilterRequest[Target]) MatchRequestT(req *http.Request) (DecoderT[Target], error) {
//
//	mediaType, mediaTypeError := contenttype.GetMediaType(req)
//
//	if mediaTypeError != nil {
//
//		return nil, mediaTypeError
//	}
//
//	ok := content_type.MediaTypes(this.ContentTypes()).MatchContentType(mediaType)
//	if !ok {
//		return nil, nil
//	}
//
//	return this.DecoderT, mediaTypeError
//
//}
