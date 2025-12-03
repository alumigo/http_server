package handler

func Handlers2[Req any](handlers ...Handler[Req]) Handler[Req] {

	return func(req Req) error {

		var err error
		for _, handler := range handlers {
			err = handler(req)
			if err != nil {
				return err
			}
		}

		return nil
	}
}

func Handlers[Req any](handlers []Handler[Req]) Handler[Req] {

	return func(req Req) error {

		var err error
		for _, handler := range handlers {
			err = handler(req)
			if err != nil {
				return err
			}
		}

		return nil
	}
}

//func Test() {
//
//}
