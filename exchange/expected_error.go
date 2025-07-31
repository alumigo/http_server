package http_server_exchange

type ExpectedError[Req any, Res any] struct {
	Exchange[Req, Res]
	errors []error
}

func NewExpectedError[Req any, Res any](
	transaction Exchange[Req, Res],
	errors []error,
) *ExpectedError[Req, Res] {
	return &ExpectedError[Req, Res]{
		Exchange: transaction,
		errors:   errors,
	}
}

func (e *ExpectedError[Req, Res]) Unwrap() any {

	return e.Exchange
}

func (e *ExpectedError[Req, Res]) Errors() []error {

	return e.errors
}
