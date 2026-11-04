package transaction

type ComposeStatus struct {
	status uint16
}

func (this *ComposeStatus) SetStatus(status uint16) {

	this.status = status
}

func (this *ComposeStatus) Status() uint16 {

	return this.status
}
