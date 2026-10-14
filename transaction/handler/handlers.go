package handler

func Handlers[Req any, Res any](
	handlers ...Handler[Req, Res],
) Handler[Req, Res] {

	return func(req *Param[Req, Res]) error {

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
