package http_server_handler_error

import (
	"context"
)

type Generic struct {
}

func NewGeneric() *Generic {

	return &Generic{}
}

func (receiver *Generic) Status() int {

	return 500
}

func (receiver *Generic) Handle(
	ctx context.Context,
	in error,
	out map[string]any,
) (map[string]any, error) {

	out["message"] = "Internal Server Error, " + in.Error()
	return out, nil

}
