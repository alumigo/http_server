package handler

import (
	"github.com/aeralia/http_server/body"
)

func Validated[Req body.Validatable, Res any](p *Param[Req, Res]) error {

	err := p.Request.Validate()
	return err
}

//func Validated2[Req body.Validatable2[Req], TransformerSchema any](p *Param[Req, TransformerSchema]) error {
//
//	// TODO CACHE
//	err := p.Request.Validator().ValidateT(p.Request)
//	return err
//}
