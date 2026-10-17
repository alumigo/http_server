package handler

func RequestResponsePointerError[Req any, Res any](fn func(*Req) (*Res, error)) Handler[*Req, *Res] {

	return func(p *Param[*Req, *Res]) (err error) {

		p.Response, err = fn(p.Request)
		return
	}
}
