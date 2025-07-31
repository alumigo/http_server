package http_server_errors

type Decoder struct {
	Fields   []string `json:"field"`
	Code     string
	Previous error
}

func (receiver *Decoder) Error() string {

	return receiver.Previous.Error()
}

func (receiver *Decoder) Unwrap() error {

	return receiver.Previous
}
