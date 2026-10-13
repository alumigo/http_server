package handler

func Handlers[Req any, Res any, Err error](handlers ...Handler[Req, Res, Err]) Handler[Req, Res, Err] {

	return func(req *Param[Req, Res, Err]) (bool, error) {

		for _, v := range handlers {

			ok, err := v(req)
			if ok || err != nil {
				return ok, err
			}

		}

		return false, nil
	}

}
