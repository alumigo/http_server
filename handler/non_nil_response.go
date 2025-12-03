package handler

func NonNilResponse[Req any, Res any](p *Param[Req, *Res]) error {

	if p.Response == nil {
		p.Response = new(Res)
	}
	return nil
}
