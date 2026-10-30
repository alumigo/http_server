package handler

// TODO REMOVE
func NonNilResponse[Req, Res, Data any](p *Parameter[Req, *Res, Data]) error {

	if p.Response == nil {
		p.Response = new(Res)
	}
	return nil
}
