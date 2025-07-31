package http_server_handler

import (
	"context"
	"github.com/aeralia/http_server/http_server_body"
)

func Validated[Req http_server_body.Validatable, Res any](ctx context.Context, req Req, res Res) (Res, error) {

	err := req.Validate()
	return res, err
}
