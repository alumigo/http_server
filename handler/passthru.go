package handler

import "context"

func Passthru[Req any, Res any](_ context.Context, _ Req, res Res) (Res, error) {

	return res, nil
}
