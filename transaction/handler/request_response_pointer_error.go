package handler

//func RequestResponsePointerError[Req, Res, Data any](fn func(*Req) (*Res, error)) Handler[*Req, *Res, Data] {
//
//	return func(p *Parameter[*Req, *Res, Data]) (err error) {
//
//		p.Response, err = fn(p.Request)
//		return
//	}
//}
