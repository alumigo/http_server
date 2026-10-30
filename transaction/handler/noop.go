package handler

func Noop[Req, Res, Data any](*Parameter[Req, Res, Data]) error {

	return nil
}
