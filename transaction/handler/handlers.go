package handler

func Handlers[Req any, Res any, Data any](
	handlers ...Handler[Req, Res, Data],
) Handler[Req, Res, Data] {

	return func(req *Parameter[Req, Res, Data]) error {

		var err error

		for _, v := range handlers {

			err = v(req)
			if err != nil {
				return err
			}
		}
		return nil
	}

}
