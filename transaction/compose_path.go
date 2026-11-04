package transaction

type ComposePath struct {
	path string
}

func (this *ComposePath) SetPath(path string) {

	this.path = path
}

func (this *ComposePath) Path() string {

	return this.path
}
