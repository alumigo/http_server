package handler

func Handlers[Req, Res any, Err error, Data any](handlers ...Handler[Req, Res, Err, Data]) Handler[Req, Res, Err, Data] {

	return func(req *Parameter[Req, Res, Err, Data]) (bool, error) {

		for _, v := range handlers {

			ok, err := v(req)
			if ok || err != nil {
				return ok, err
			}

		}

		return false, nil
	}

}
