package handler

func Handlers[Req any, Res any, Err error](handlers ...Handler[Req, Res, Err]) Handler[Req, Res, Err] {

	return func(req *Param[Req, Res, Err]) error {

		var err error

		for _, v := range handlers {

			err = v(req)
			if err == nil {
				return nil
			}
		}

		return nil
	}

}
