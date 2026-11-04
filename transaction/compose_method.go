package transaction

type ComposeMethod struct {
	method string
}

func (this *ComposeMethod) SetMethod(method string) {

	this.method = method
}

func (this *ComposeMethod) Method() string {

	return this.method
}
