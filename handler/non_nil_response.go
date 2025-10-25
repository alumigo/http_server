package handler

import "context"

func NonNilResponse[Req any, Res any](_ context.Context, _ Req, res *Res) (*Res, error) {

	if res == nil {
		return new(Res), nil
	}
	return res, nil
}
