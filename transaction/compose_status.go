package transaction

type ComposeStatus struct {
	status int
}

func (this *ComposeStatus) SetStatus(status int) {

	this.status = status
}

func (this *ComposeStatus) Status() int {

	return this.status
}
