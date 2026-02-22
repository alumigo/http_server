package handler

func Noop[Req any, Res any](*Param[Req, Res]) error {

	return nil
}
