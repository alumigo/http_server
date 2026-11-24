package encoder

type ComposeStatusHeader[Data any] struct {
}

func (this *ComposeStatusHeader[Data]) Encode(param Parameter[Data]) {

	param.ResponseWriter.WriteHeader(param.StatusCode)

}
