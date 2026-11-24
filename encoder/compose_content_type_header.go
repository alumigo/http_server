package encoder

type ComposeContentTypeHeader[Data any] struct {
}

func (this *ComposeContentTypeHeader[Data]) Encode(param Parameter[Data]) {

	param.ResponseWriter.Header().Set("content-type", param.ContentType.String())

}
