package http_server_handleable

import err_container "github.com/aeralia/errors/errors/container"

type HandleableError[Error error] struct {
	Handleable
	err_container.ErrorContainer[Error]
}

func NewHandleableError[Error error](
	handleable Handleable,
	err Error,
) *HandleableError[Error] {
	return &HandleableError[Error]{
		Handleable:     handleable,
		ErrorContainer: err_container.NewErrorContainer[Error](err),
	}
}
