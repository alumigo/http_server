package encoder

type ComposeStatusHeader[Data any] struct {
}

func (this *ComposeStatusHeader[Data]) Encode(param Parameter[Data]) {

	param.Writer.WriteHeader(param.StatusCode)

}
